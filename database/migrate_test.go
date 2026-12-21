package database

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"io/fs"
	"sort"
	"strings"
	"testing"
	"testing/fstest"

	sqlmigrations "insurance-claims-api/sql"
)

type migFakeState struct {
	applied  map[string]bool
	executed []string
}

type migFakeConnector struct {
	state *migFakeState
}

func (c *migFakeConnector) Connect(context.Context) (driver.Conn, error) {
	return &migFakeConn{state: c.state}, nil
}

func (c *migFakeConnector) Driver() driver.Driver { return migFakeDriver{} }

type migFakeDriver struct{}

func (migFakeDriver) Open(string) (driver.Conn, error) { return nil, errors.New("not implemented") }

type migFakeConn struct {
	state *migFakeState
}

func (c *migFakeConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("not implemented") }
func (c *migFakeConn) Close() error                        { return nil }
func (c *migFakeConn) Begin() (driver.Tx, error)           { return &migFakeTx{}, nil }
func (c *migFakeConn) BeginTx(context.Context, driver.TxOptions) (driver.Tx, error) {
	return &migFakeTx{}, nil
}

func (c *migFakeConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	if strings.Contains(query, "SELECT EXISTS") && len(args) == 1 {
		version, _ := args[0].Value.(string)
		return &migBoolRows{val: c.state.applied[version]}, nil
	}
	return nil, errors.New("unexpected query")
}

func (c *migFakeConn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	switch {
	case strings.Contains(query, "CREATE TABLE IF NOT EXISTS schema_migrations"):
		return driver.RowsAffected(0), nil
	case strings.Contains(query, "INSERT INTO schema_migrations"):
		if len(args) == 1 {
			version, _ := args[0].Value.(string)
			c.state.applied[version] = true
		}
		return driver.RowsAffected(1), nil
	default:
		c.state.executed = append(c.state.executed, query)
		return driver.RowsAffected(0), nil
	}
}

type migFakeTx struct{}

func (*migFakeTx) Commit() error   { return nil }
func (*migFakeTx) Rollback() error { return nil }

type migBoolRows struct {
	val  bool
	done bool
}

func (*migBoolRows) Columns() []string { return []string{"exists"} }
func (*migBoolRows) Close() error      { return nil }
func (r *migBoolRows) Next(dest []driver.Value) error {
	if r.done {
		return io.EOF
	}
	dest[0] = r.val
	r.done = true
	return nil
}

func TestMigrateOrderAndIdempotency(t *testing.T) {
	state := &migFakeState{applied: map[string]bool{}}
	sqlDB := sql.OpenDB(&migFakeConnector{state: state})
	t.Cleanup(func() { _ = sqlDB.Close() })
	db := &DB{DB: sqlDB}

	fsys := fstest.MapFS{
		"002_second.up.sql":   {Data: []byte("CREATE TABLE b ();")},
		"001_first.up.sql":    {Data: []byte("CREATE TABLE a ();")},
		"001_first.down.sql":  {Data: []byte("DROP TABLE a;")},
		"002_second.down.sql": {Data: []byte("DROP TABLE b;")},
	}

	if err := db.Migrate(context.Background(), fsys); err != nil {
		t.Fatalf("first Migrate failed: %v", err)
	}
	if len(state.executed) != 2 || state.executed[0] != "CREATE TABLE a ();" || state.executed[1] != "CREATE TABLE b ();" {
		t.Fatalf("unexpected executed migrations: %#v", state.executed)
	}

	// Повторный запуск должен пропустить уже применённые миграции
	if err := db.Migrate(context.Background(), fsys); err != nil {
		t.Fatalf("second Migrate failed: %v", err)
	}
	if len(state.executed) != 2 {
		t.Fatalf("expected already applied migrations to be skipped, got %#v", state.executed)
	}
}

func TestEmbeddedUpMigrationsPresent(t *testing.T) {
	files, err := fs.Glob(sqlmigrations.UpMigrations, "*.up.sql")
	if err != nil {
		t.Fatalf("glob embedded migrations: %v", err)
	}
	sort.Strings(files)

	want := []string{
		"001_create_users.up.sql",
		"002_create_policies.up.sql",
		"003_create_claims.up.sql",
	}
	if len(files) != len(want) {
		t.Fatalf("embedded migrations = %v, want %v", files, want)
	}
	for i := range want {
		if files[i] != want[i] {
			t.Errorf("migration[%d] = %q, want %q", i, files[i], want[i])
		}
	}
}
