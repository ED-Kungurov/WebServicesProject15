package repository

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"insurance-claims-api/apperror"
	"insurance-claims-api/models"
)

// Сразу при компиляции проверяем, что реализации подходят под интерфейсы
var (
	_ UserRepository   = (*PostgresUserRepository)(nil)
	_ PolicyRepository = (*PostgresPolicyRepository)(nil)
	_ ClaimRepository  = (*PostgresClaimRepository)(nil)
)

type recordedCall struct {
	query string
	args  []driver.NamedValue
}

type fakeDBState struct {
	calls        []recordedCall
	queryErr     error
	execErr      error
	rowsAffected int64
	columns      []string
	rows         [][]driver.Value
}

type fakeConnector struct {
	state *fakeDBState
}

func (c *fakeConnector) Connect(context.Context) (driver.Conn, error) {
	return &fakeConn{state: c.state}, nil
}

func (c *fakeConnector) Driver() driver.Driver { return fakeDriver{} }

type fakeDriver struct{}

func (fakeDriver) Open(string) (driver.Conn, error) {
	return nil, errors.New("not implemented")
}

type fakeConn struct {
	state *fakeDBState
}

func (c *fakeConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("not implemented") }
func (c *fakeConn) Close() error                        { return nil }
func (c *fakeConn) Begin() (driver.Tx, error)           { return nil, errors.New("not implemented") }

func (c *fakeConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	c.state.calls = append(c.state.calls, recordedCall{query: query, args: args})
	if c.state.queryErr != nil {
		return nil, c.state.queryErr
	}
	return &fakeRows{columns: c.state.columns, data: c.state.rows}, nil
}

func (c *fakeConn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	c.state.calls = append(c.state.calls, recordedCall{query: query, args: args})
	if c.state.execErr != nil {
		return nil, c.state.execErr
	}
	return driver.RowsAffected(c.state.rowsAffected), nil
}

type fakeRows struct {
	columns []string
	data    [][]driver.Value
	idx     int
}

func (r *fakeRows) Columns() []string { return r.columns }
func (r *fakeRows) Close() error      { return nil }

func (r *fakeRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.data) {
		return io.EOF
	}
	copy(dest, r.data[r.idx])
	r.idx++
	return nil
}

func newFakeDB(t *testing.T, state *fakeDBState) *sql.DB {
	t.Helper()
	db := sql.OpenDB(&fakeConnector{state: state})
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestUserRepository(t *testing.T) {
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)

	t.Run("create defaults role and maps row", func(t *testing.T) {
		state := &fakeDBState{
			columns: []string{"id", "email", "password_hash", "role", "created_at"},
			rows:    [][]driver.Value{{int64(1), "a@b.com", "hash", "client", now}},
		}
		repo := NewPostgresUserRepository(newFakeDB(t, state))

		user, err := repo.Create(context.Background(), models.User{
			Email:        "a@b.com",
			PasswordHash: "hash",
		})
		if err != nil {
			t.Fatalf("Create failed: %v", err)
		}
		if user.ID != 1 || user.Role != models.RoleClient {
			t.Fatalf("unexpected user: %+v", user)
		}
		if len(state.calls) != 1 || !strings.Contains(state.calls[0].query, "$1") || !strings.Contains(state.calls[0].query, "$3") {
			t.Fatalf("expected parameterized query, got %+v", state.calls)
		}
		if state.calls[0].args[2].Value != "client" {
			t.Fatalf("expected default role client, got %v", state.calls[0].args[2].Value)
		}
	})

	t.Run("get by id maps ErrNoRows to apperror.ErrNotFound", func(t *testing.T) {
		state := &fakeDBState{columns: []string{"id", "email", "password_hash", "role", "created_at"}}
		repo := NewPostgresUserRepository(newFakeDB(t, state))

		_, err := repo.GetByID(context.Background(), 99)
		if !errors.Is(err, apperror.ErrNotFound) {
			t.Fatalf("expected apperror.ErrNotFound, got %v", err)
		}
	})

	t.Run("get by email maps ErrNoRows to apperror.ErrNotFound", func(t *testing.T) {
		state := &fakeDBState{columns: []string{"id", "email", "password_hash", "role", "created_at"}}
		repo := NewPostgresUserRepository(newFakeDB(t, state))

		_, err := repo.GetByEmail(context.Background(), "missing@example.com")
		if !errors.Is(err, apperror.ErrNotFound) {
			t.Fatalf("expected apperror.ErrNotFound, got %v", err)
		}
	})

	t.Run("create maps unique violation to apperror.ErrConflict", func(t *testing.T) {
		state := &fakeDBState{queryErr: &pgconn.PgError{Code: pgCodeUniqueViolation}}
		repo := NewPostgresUserRepository(newFakeDB(t, state))

		_, err := repo.Create(context.Background(), models.User{Email: "dup@example.com", PasswordHash: "hash"})
		if !errors.Is(err, apperror.ErrConflict) {
			t.Fatalf("expected apperror.ErrConflict, got %v", err)
		}
	})
}

func TestPolicyRepository(t *testing.T) {
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)

	t.Run("list builds parameterized filters", func(t *testing.T) {
		state := &fakeDBState{
			columns: []string{"id", "user_id", "policy_number", "type", "coverage_limit", "deductible", "valid_from", "valid_to", "status"},
			rows:    [][]driver.Value{{int64(10), int64(7), "POL-1", "auto", float64(500000), float64(0), from, to, "active"}},
		}
		repo := NewPostgresPolicyRepository(newFakeDB(t, state))

		userID := int64(7)
		status := models.PolicyStatusActive
		list, err := repo.List(context.Background(), PolicyFilter{UserID: &userID, Status: &status})
		if err != nil {
			t.Fatalf("List failed: %v", err)
		}
		if len(list) != 1 || list[0].Type != models.PolicyTypeAuto || list[0].Status != models.PolicyStatusActive {
			t.Fatalf("unexpected policies: %+v", list)
		}
		call := state.calls[0]
		if !strings.Contains(call.query, "user_id = $1") || !strings.Contains(call.query, "status = $2") {
			t.Fatalf("unexpected list query: %s", call.query)
		}
		if len(call.args) != 2 || call.args[0].Value != int64(7) || call.args[1].Value != "active" {
			t.Fatalf("unexpected args: %+v", call.args)
		}
	})

	t.Run("delete returns ErrNotFound when no rows affected", func(t *testing.T) {
		state := &fakeDBState{rowsAffected: 0}
		repo := NewPostgresPolicyRepository(newFakeDB(t, state))

		if err := repo.Delete(context.Background(), 42); !errors.Is(err, apperror.ErrNotFound) {
			t.Fatalf("expected apperror.ErrNotFound, got %v", err)
		}
	})

	t.Run("delete maps FK violation to ErrConflict", func(t *testing.T) {
		state := &fakeDBState{execErr: &pgconn.PgError{Code: pgCodeForeignKeyViolation}}
		repo := NewPostgresPolicyRepository(newFakeDB(t, state))

		if err := repo.Delete(context.Background(), 42); !errors.Is(err, apperror.ErrConflict) {
			t.Fatalf("expected apperror.ErrConflict, got %v", err)
		}
	})
}

func TestClaimRepository(t *testing.T) {
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	incident := time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC)

	t.Run("list joins policies when filtered by userId", func(t *testing.T) {
		state := &fakeDBState{
			columns: []string{"id", "policy_id", "incident_date", "description", "claimed_amount", "approved_amount", "status", "created_at", "updated_at"},
			rows:    [][]driver.Value{{int64(3), int64(10), incident, "ДТП", float64(150000), nil, "submitted", now, now}},
		}
		repo := NewPostgresClaimRepository(newFakeDB(t, state))

		userID := int64(7)
		policyID := int64(10)
		status := models.ClaimStatusSubmitted
		claims, err := repo.List(context.Background(), ClaimFilter{UserID: &userID, PolicyID: &policyID, Status: &status})
		if err != nil {
			t.Fatalf("List failed: %v", err)
		}
		if len(claims) != 1 || claims[0].ApprovedAmount != nil || claims[0].Status != models.ClaimStatusSubmitted {
			t.Fatalf("unexpected claims: %+v", claims)
		}
		q := state.calls[0].query
		if !strings.Contains(q, "JOIN policies p") || !strings.Contains(q, "p.user_id = $1") || !strings.Contains(q, "c.policy_id = $2") || !strings.Contains(q, "c.status = $3") {
			t.Fatalf("unexpected claim list query: %s", q)
		}
	})

	t.Run("update status scans non-null approved amount", func(t *testing.T) {
		state := &fakeDBState{
			columns: []string{"id", "policy_id", "incident_date", "description", "claimed_amount", "approved_amount", "status", "created_at", "updated_at"},
			rows:    [][]driver.Value{{int64(3), int64(10), incident, "ДТП", float64(150000), float64(120000), "approved", now, now}},
		}
		repo := NewPostgresClaimRepository(newFakeDB(t, state))

		amount := 120000.0
		updated, err := repo.UpdateStatus(context.Background(), 3, models.ClaimStatusApproved, &amount)
		if err != nil {
			t.Fatalf("UpdateStatus failed: %v", err)
		}
		if updated.ApprovedAmount == nil || *updated.ApprovedAmount != 120000.0 {
			t.Fatalf("unexpected approved amount: %v", updated.ApprovedAmount)
		}
		if !strings.Contains(state.calls[0].query, "COALESCE($2, approved_amount)") {
			t.Fatalf("expected COALESCE in update query, got %s", state.calls[0].query)
		}
	})

	t.Run("get by id maps ErrNoRows to ErrNotFound", func(t *testing.T) {
		state := &fakeDBState{columns: []string{"id", "policy_id", "incident_date", "description", "claimed_amount", "approved_amount", "status", "created_at", "updated_at"}}
		repo := NewPostgresClaimRepository(newFakeDB(t, state))

		if _, err := repo.GetByID(context.Background(), 404); !errors.Is(err, apperror.ErrNotFound) {
			t.Fatalf("expected apperror.ErrNotFound, got %v", err)
		}
	})
}

func TestMapPgError(t *testing.T) {
	tests := []struct {
		code       string
		fkConflict bool
		wantTarget error
	}{
		{code: pgCodeUniqueViolation, wantTarget: apperror.ErrConflict},
		{code: pgCodeForeignKeyViolation, fkConflict: false, wantTarget: apperror.ErrInvalidInput},
		{code: pgCodeForeignKeyViolation, fkConflict: true, wantTarget: apperror.ErrConflict},
		{code: pgCodeCheckViolation, wantTarget: apperror.ErrInvalidInput},
		{code: pgCodeInvalidTextRepr, wantTarget: apperror.ErrInvalidInput},
	}

	for _, tc := range tests {
		err := mapPgError(&pgconn.PgError{Code: tc.code}, "op", "", "", tc.fkConflict)
		if !errors.Is(err, tc.wantTarget) {
			t.Errorf("code=%s fkConflict=%v: got %v, want %v", tc.code, tc.fkConflict, err, tc.wantTarget)
		}
	}
}
