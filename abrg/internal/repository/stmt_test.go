package repository

import (
	"context"
	"testing"
)

// preparedCount returns how many statements c holds.
func preparedCount(c *stmtCache) int {
	n := 0
	c.stmts.Range(func(_, _ any) bool {
		n++
		return true
	})
	return n
}

func TestStmtCache(t *testing.T) {
	ctx := context.Background()
	repo := newFixtureRepo(t)

	t.Run("one statement per query text", func(t *testing.T) {
		for _, addr := range []string{"東京都千代田区", "東京都新宿区"} {
			if _, err := repo.FindBasicByAddress(ctx, BasicSearchParams{Address: addr, PrefCode: "all", Limit: 5}); err != nil {
				t.Fatalf("FindBasicByAddress(%q) = %v", addr, err)
			}
		}
		if got := preparedCount(repo.db); got != 1 {
			t.Errorf("prepared statements = %d, want 1", got)
		}
	})

	t.Run("queries without parameters are not kept", func(t *testing.T) {
		before := preparedCount(repo.db)
		for _, lon := range []float64{139.75, 139.76} {
			if _, err := repo.FindNearestBasic(ctx, SpatialParams{Lon: lon, Lat: 35.68, Radius: 100, Limit: 1}); err != nil {
				t.Fatalf("FindNearestBasic(%v) = %v", lon, err)
			}
		}
		if got := preparedCount(repo.db); got != before {
			t.Errorf("prepared statements = %d, want %d", got, before)
		}
	})

	t.Run("failed prepare is reported and not kept", func(t *testing.T) {
		before := preparedCount(repo.db)
		var v int
		if err := repo.db.QueryRowContext(ctx, "SELECT * FROM no_such_table WHERE x = ?", 1).Scan(&v); err == nil {
			t.Error("QueryRowContext() on a missing table = nil error")
		}
		if got := preparedCount(repo.db); got != before {
			t.Errorf("prepared statements = %d, want %d", got, before)
		}
	})
}
