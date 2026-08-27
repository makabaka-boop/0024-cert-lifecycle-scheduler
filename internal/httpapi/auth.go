package httpapi

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"

	"certlifecycle/internal/repository"
)

// authKeyFor hashes a raw API key the same way it is stored.
func hashKey(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// authRequired is true when at least one API key is provisioned, forcing the
// operator to authenticate on mutating endpoints.
type authenticator struct {
	store repository.Store
}

func newAuthenticator(store repository.Store) *authenticator {
	return &authenticator{store: store}
}

// requireAuth wraps a handler to enforce API-key authentication only when at
// least one API key has been provisioned, allowing bootstrap before any key.
func (a *authenticator) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		hasKeys, err := a.store.HasAPIKeys(r.Context())
		if err != nil {
			writeError(w, NewError(CodeInternal, "auth error", rid(r.Context())))
			return
		}
		if !hasKeys {
			next(w, r)
			return
		}
		key := r.Header.Get("X-API-Key")
		if key == "" {
			writeError(w, NewError(CodeValidation, "missing api key", rid(r.Context())))
			return
		}
		k, err := a.store.GetAPIKeyByHash(r.Context(), hashKey(key))
		if err != nil {
			if err == repository.ErrNotFound {
				writeError(w, NewError(CodeValidation, "invalid api key", rid(r.Context())))
				return
			}
			writeError(w, NewError(CodeInternal, "auth error", rid(r.Context())))
			return
		}
		if !k.Enabled {
			writeError(w, NewError(CodeValidation, "api key disabled", rid(r.Context())))
			return
		}
		ctx := context.WithValue(r.Context(), operatorKey, k.Operator)
		next(w, r.WithContext(ctx))
	}
}
