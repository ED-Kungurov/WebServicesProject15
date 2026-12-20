package database

import (
	"context"
	"testing"
	"time"
)

func TestOpenRejectsEmptyDSN(t *testing.T) {
	_, err := Open(context.Background(), "   ")
	if err == nil {
		t.Fatal("expected error for empty DSN, got nil")
	}
}

func TestOpenWithPoolRejectsInvalidPoolConfig(t *testing.T) {
	tests := []struct {
		name string
		pool PoolConfig
	}{
		{name: "negative max open", pool: PoolConfig{MaxOpenConns: -1}},
		{name: "negative max idle", pool: PoolConfig{MaxIdleConns: -1}},
		{name: "idle exceeds open", pool: PoolConfig{MaxOpenConns: 5, MaxIdleConns: 10}},
		{name: "negative max lifetime", pool: PoolConfig{ConnMaxLifetime: -time.Second}},
		{name: "negative max idle time", pool: PoolConfig{ConnMaxIdleTime: -time.Second}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := OpenWithPool(context.Background(), "postgres://localhost/test", tc.pool)
			if err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDefaultPoolConfigIsValid(t *testing.T) {
	if err := DefaultPoolConfig().validate(); err != nil {
		t.Fatalf("expected default pool config to be valid, got %v", err)
	}
}

func TestPingRejectsNilDB(t *testing.T) {
	var db *DB
	if err := db.Ping(context.Background()); err == nil {
		t.Fatal("expected error for nil DB, got nil")
	}
	if err := (&DB{}).Ping(context.Background()); err == nil {
		t.Fatal("expected error for uninitialized sql.DB, got nil")
	}
}
