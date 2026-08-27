#!/usr/bin/env bash
set -euo pipefail

# smoke_test.sh — launches the service against a real PostgreSQL, exercises the
# core lifecycle, and cleans up processes and temporary data on exit.

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TMP_DIR="$(mktemp -d)"
BIN="$TMP_DIR/server"
SERVER_PID=""
DB_CONTAINER="certlifecycle-smoke-db"
DB_PORT="${SMOKE_DB_PORT:-55432}"
BASE_URL="http://127.0.0.1:8080"

cleanup() {
  set +e
  if [[ -n "$SERVER_PID" ]]; then
    kill "$SERVER_PID" 2>/dev/null
    wait "$SERVER_PID" 2>/dev/null
  fi
  docker rm -f "$DB_CONTAINER" >/dev/null 2>&1
  rm -rf "$TMP_DIR"
}
trap cleanup EXIT

echo "==> compiling server"
(cd "$ROOT" && go build -o "$BIN" ./cmd/server)

echo "==> starting postgres container $DB_CONTAINER"
docker run -d --name "$DB_CONTAINER" \
  -e POSTGRES_USER=postgres \
  -e POSTGRES_PASSWORD=postgres \
  -e POSTGRES_DB=certlifecycle \
  -p "$DB_PORT:5432" \
  postgres:16-alpine >/dev/null

echo "==> waiting for postgres"
for _ in $(seq 1 30); do
  if docker exec "$DB_CONTAINER" pg_isready -U postgres -d certlifecycle >/dev/null 2>&1; then
    break
  fi
  sleep 1
done

DATABASE_URL="postgres://postgres:postgres@127.0.0.1:$DB_PORT/certlifecycle?sslmode=disable"

echo "==> starting server"
DATABASE_URL="$DATABASE_URL" HTTP_ADDR=":8080" DEFAULT_LEAD_DAYS="30" SCAN_INTERVAL="5s" \
  "$BIN" >"$TMP_DIR/server.log" 2>&1 &
SERVER_PID=$!

echo "==> waiting for healthz"
for _ in $(seq 1 30); do
  if curl -sf "$BASE_URL/healthz" >/dev/null 2>&1; then
    break
  fi
  sleep 1
done

echo "==> verifying healthz"
HEALTH="$(curl -sf "$BASE_URL/healthz")"
echo "$HEALTH" | grep -q '"status":"ok"'
echo "healthz OK: $HEALTH"

echo "==> registering domain"
DOMAIN_JSON="$(curl -sf -X POST "$BASE_URL/api/v1/domains" \
  -H 'Content-Type: application/json' \
  -d '{"name":"example.com","owner_team":"infra","description":"smoke test"}')"
DOMAIN_ID="$(echo "$DOMAIN_JSON" | sed -E 's/.*"id":"([^"]+)".*/\1/')"
echo "domain id: $DOMAIN_ID"

echo "==> submitting certificate request"
REQ_JSON="$(curl -sf -X POST "$BASE_URL/api/v1/certificates/requests" \
  -H 'Content-Type: application/json' \
  -d "{\"domain_id\":\"$DOMAIN_ID\",\"common_name\":\"example.com\",\"san\":[\"www.example.com\"],\"validity_days\":30,\"csr_pem\":\"dummy-csr\",\"idempotency_key\":\"smoke-$(date +%s)\",\"requested_by\":\"admin\"}")"
echo "$REQ_JSON" | grep -q '"status":"ACTIVE"'
echo "request OK: $REQ_JSON"

echo "==> listing certificates"
CERTS="$(curl -sf "$BASE_URL/api/v1/certificates")"
CERT_ID="$(echo "$CERTS" | sed -E 's/.*"id":"([^"]+)".*/\1/')"
echo "certificate id: $CERT_ID"

echo "==> querying expiring certificates"
curl -sf "$BASE_URL/api/v1/certificates/expiring?days=30" >/dev/null
echo "expiring query OK"

echo "==> checking renewal plan"
curl -sf "$BASE_URL/api/v1/certificates/$CERT_ID/renewal-plan" >/dev/null
echo "renewal plan OK"

echo "==> revoking certificate"
curl -sf -X POST "$BASE_URL/api/v1/certificates/$CERT_ID/revoke" \
  -H 'Content-Type: application/json' \
  -d '{"reason":"key_compromise","operator":"smoke"}' >/dev/null
echo "revoke OK"

echo "==> verifying event replay"
EVENTS="$(curl -sf "$BASE_URL/api/v1/certificates/$CERT_ID/events")"
echo "$EVENTS" | grep -q 'revoked'
echo "event replay OK"

echo "==> creating renewal policy"
curl -sf -X POST "$BASE_URL/api/v1/policies" \
  -H 'Content-Type: application/json' \
  -d '{"scope_type":"default","scope_value":"","lead_days":30,"strategy":"manual","rotation_rule":"weekly"}' >/dev/null
echo "policy create OK"

echo "==> querying aggregate stats"
curl -sf "$BASE_URL/api/v1/stats" >/dev/null
echo "stats OK"

echo "==> querying audit replay"
curl -sf "$BASE_URL/api/v1/audit?entity_type=certificate" >/dev/null
echo "audit replay OK"

echo "==> exporting CRL-style revocations"
curl -sf "$BASE_URL/api/v1/certificates/crl" >/dev/null
echo "crl export OK"

echo "==> smoke test PASSED"
