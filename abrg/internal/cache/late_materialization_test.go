package cache

import (
	"context"
	"testing"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/infra/config"
)

// TestNewDuckDBCache_DisablesLateMaterialization pins that ORDER BY ... LIMIT
// queries on the cache are not rewritten into a rowid rescan of the table.
func TestNewDuckDBCache_DisablesLateMaterialization(t *testing.T) {
	ctx := context.Background()
	c, err := newDuckDBCache(ctx, quickstartCachePath, config.CacheConfig{DuckDBThreads: "1"})
	if err != nil {
		t.Fatalf("newDuckDBCache() = %v", err)
	}
	defer func() { _ = c.Close() }()

	var got int64
	if err := c.DB().QueryRowContext(ctx, "SELECT current_setting('late_materialization_max_rows')").Scan(&got); err != nil {
		t.Fatalf("current_setting() = %v", err)
	}
	if got != 0 {
		t.Errorf("late_materialization_max_rows = %d, want 0", got)
	}
}
