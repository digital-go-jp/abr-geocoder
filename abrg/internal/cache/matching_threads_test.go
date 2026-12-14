package cache

import (
	"os"
	"testing"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/infra/config"
)

// TestNewDuckDBCacheForMatching_Threads pins that matching runs DuckDB on one thread
// unless ABRG_DUCKDB_THREADS says otherwise.
func TestNewDuckDBCacheForMatching_Threads(t *testing.T) {
	tests := []struct {
		name  string
		env   string
		unset bool
		want  int64
	}{
		{name: "unset", unset: true, want: 1},
		{name: "set", env: "3", want: 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(config.EnvDuckDBThreads, tt.env)
			if tt.unset {
				if err := os.Unsetenv(config.EnvDuckDBThreads); err != nil {
					t.Fatalf("Unsetenv() = %v", err)
				}
			}

			c, err := NewDuckDBCacheForMatching(t.Context(), quickstartCachePath)
			if err != nil {
				t.Fatalf("NewDuckDBCacheForMatching() = %v", err)
			}
			defer func() { _ = c.Close() }()

			var got int64
			if err := c.DB().QueryRowContext(t.Context(), "SELECT current_setting('threads')").Scan(&got); err != nil {
				t.Fatalf("current_setting() = %v", err)
			}
			if got != tt.want {
				t.Errorf("threads = %d, want %d", got, tt.want)
			}
		})
	}
}
