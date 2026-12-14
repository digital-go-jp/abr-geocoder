package duckdb

import (
	"context"
	"path/filepath"
	"testing"
)

// The pool hands out several connections, and each must see the function.
func TestOpen_RegistersEditDistance(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "test.duckdb"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer func() { _ = db.Close() }()

	ctx := context.Background()
	for i := range 3 {
		conn, err := db.Conn(ctx)
		if err != nil {
			t.Fatalf("Conn %d: %v", i, err)
		}
		defer func() { _ = conn.Close() }()

		var got int
		query := "SELECT " + EditDistanceFunc + "('霞ガ席1', '霞ガ関1@')"
		if err := conn.QueryRowContext(ctx, query).Scan(&got); err != nil {
			t.Fatalf("connection %d: %v", i, err)
		}
		if got != 4 {
			t.Errorf("connection %d: distance = %d, want 4", i, got)
		}
	}
}
