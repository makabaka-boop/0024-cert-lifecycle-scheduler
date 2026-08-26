package postgres

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"io"
	"strings"
	"testing"
	"time"

	"certlifecycle/internal/domain"
	"certlifecycle/internal/service"
)

const renewalConnectionDriverName = "renewal-connection-regression"

type renewalConnectionDriver struct{}

func (renewalConnectionDriver) Open(string) (driver.Conn, error) {
	return &renewalConnectionConn{}, nil
}

type renewalConnectionConn struct{}

func (*renewalConnectionConn) Prepare(string) (driver.Stmt, error) {
	return nil, driver.ErrSkip
}

func (*renewalConnectionConn) Close() error { return nil }

func (*renewalConnectionConn) Begin() (driver.Tx, error) {
	return nil, driver.ErrSkip
}

func (*renewalConnectionConn) QueryContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Rows, error) {
	if strings.Contains(query, "FROM renewal_plan") {
		now := time.Date(2026, time.August, 26, 12, 0, 0, 0, time.UTC)
		return &renewalConnectionRows{
			columns: []string{
				"id", "certificate_id", "window_start", "due_at", "status",
				"strategy", "rotation_reason", "last_reminded_at", "created_at", "updated_at",
			},
			values: []driver.Value{
				"plan-existing", "cert-active", now.Add(-24 * time.Hour), now.Add(7 * 24 * time.Hour),
				string(domain.PlanPending), "default", nil, nil, now, now,
			},
		}, nil
	}

	return &renewalConnectionRows{
		columns: []string{"ok"},
		values:  []driver.Value{true},
	}, nil
}

type renewalConnectionRows struct {
	columns []string
	values  []driver.Value
	read    bool
}

func (r *renewalConnectionRows) Columns() []string { return r.columns }
func (r *renewalConnectionRows) Close() error      { return nil }

func (r *renewalConnectionRows) Next(dest []driver.Value) error {
	if r.read {
		return io.EOF
	}
	r.read = true
	copy(dest, r.values)
	return nil
}

type renewalConnectionStore struct {
	*Repo
	cert *domain.Certificate
}

func (s *renewalConnectionStore) GetCertificateByID(ctx context.Context, id string) (*domain.Certificate, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT certificate for renewal validation")
	if err != nil {
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	if id != s.cert.ID {
		return nil, context.Canceled
	}
	return s.cert, nil
}

func TestGetRenewalPlanExistingPlanReleasesSingleDatabaseConnection(t *testing.T) {
	sql.Register(renewalConnectionDriverName, renewalConnectionDriver{})
	db, err := sql.Open(renewalConnectionDriverName, "")
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	repo := &Repo{db: db}
	store := &renewalConnectionStore{
		Repo: repo,
		cert: &domain.Certificate{
			ID:     "cert-active",
			Status: domain.CertActive,
		},
	}
	svc := service.New(store, nil, nil, 30)

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	plan, err := svc.GetRenewalPlan(ctx, store.cert.ID)
	if err != nil {
		t.Fatalf("get existing renewal plan with one database connection: %v", err)
	}
	if plan.ID != "plan-existing" || plan.CertificateID != store.cert.ID {
		t.Fatalf("got plan %q for certificate %q", plan.ID, plan.CertificateID)
	}
}
