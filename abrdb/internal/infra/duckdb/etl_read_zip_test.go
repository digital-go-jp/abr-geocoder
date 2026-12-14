package duckdb

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/digital-go-jp/abr-geocoder/common/duck"
)

// TestReadZipSQL_PathWithQuote checks that a CSV under a directory whose name contains a quote is read.
// A plain CSV stands in for the zip:// URL,
// so the test needs no download of the community zipfs extension.
func TestReadZipSQL_PathWithQuote(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "it's")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "mt_town_all.csv")
	if err := os.WriteFile(path, []byte("lg_code,status_flg\n011011,1\n011029,0\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	d, err := duck.Open("")
	if err != nil {
		t.Fatalf("open duckdb: %v", err)
	}
	defer func() { _ = d.Close() }()
	ctx := t.Context()

	query := readZipSQL("text_data", []string{"lg_code"}, map[string]string{"lg_code": "VARCHAR"}, "status_flg IN ('1')")
	if _, err := d.ExecContext(ctx, query, path); err != nil {
		t.Fatalf("read csv: %v", err)
	}

	var got string
	if err := d.QueryRowContext(ctx, "SELECT lg_code FROM text_data").Scan(&got); err != nil {
		t.Fatalf("query text_data: %v", err)
	}
	if got != "011011" {
		t.Errorf("lg_code = %q, want 011011", got)
	}
}

func TestZipCSVURL(t *testing.T) {
	got := zipCSVURL("/data/it's/mt_town_all.csv.zip")
	want := "zip:///data/it's/mt_town_all.csv.zip/mt_town_all.csv"
	if got != want {
		t.Errorf("zipCSVURL = %q, want %q", got, want)
	}
}
