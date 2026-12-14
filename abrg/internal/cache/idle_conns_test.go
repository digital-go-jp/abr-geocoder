package cache

import (
	"database/sql"
	"runtime"
	"testing"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/infra/config"
)

// TestNewDuckDBCache_KeepsIdleConnections pins that connections used at once stay open afterwards,
// so the statements prepared on them are reused.
func TestNewDuckDBCache_KeepsIdleConnections(t *testing.T) {
	const workers = 4
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(workers))

	ctx := t.Context()
	c, err := newDuckDBCache(ctx, quickstartCachePath, config.CacheConfig{DuckDBThreads: "1"})
	if err != nil {
		t.Fatalf("newDuckDBCache() = %v", err)
	}
	defer func() { _ = c.Close() }()

	conns := make([]*sql.Conn, workers)
	for i := range conns {
		if conns[i], err = c.DB().Conn(ctx); err != nil {
			t.Fatalf("Conn() = %v", err)
		}
	}
	for _, conn := range conns {
		if err := conn.Close(); err != nil {
			t.Fatalf("Close() = %v", err)
		}
	}

	if st := c.DB().Stats(); st.Idle != workers || st.MaxIdleClosed != 0 {
		t.Errorf("idle = %d, closed for the idle limit = %d, want %d and 0", st.Idle, st.MaxIdleClosed, workers)
	}
}
