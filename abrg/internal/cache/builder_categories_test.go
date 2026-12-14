package cache

import (
	"context"
	"database/sql"
	"maps"
	"path/filepath"
	"testing"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/infra/duckdb"
)

// The tests in this file run the real build SQL for every enabled_category
// against a small in-memory database attached as pg, checking that a
// single-category build works without the other categories' cache tables.

// fakePGSourceSQL creates the attached pg database schema with one city
// (131016), one residential machiaza (0001000, rsdt_addr_flg=1, one block)
// and one parcel machiaza (0002000, rsdt_addr_flg=0, one parcel).
const fakePGSourceSQL = `
CREATE SCHEMA pg.public;
CREATE TABLE pg.public.mt_pref_unified (lg_code VARCHAR, pref VARCHAR, rep_lon FLOAT, rep_lat FLOAT);
CREATE TABLE pg.public.mt_city_unified (lg_code VARCHAR, county VARCHAR, city VARCHAR, ward VARCHAR, rep_lon FLOAT, rep_lat FLOAT);
CREATE TABLE pg.public.mt_town_unified (
	lg_code VARCHAR, machiaza_id VARCHAR, rsdt_addr_flg INTEGER, koaza_aka_code INTEGER,
	oaza_cho VARCHAR, chome VARCHAR, koaza VARCHAR, machiaza_dist VARCHAR, wake_num_flg INTEGER,
	rep_lon FLOAT, rep_lat FLOAT);
CREATE TABLE pg.public.mt_rsdtdsp_blk_unified (
	lg_code VARCHAR, machiaza_id VARCHAR, blk_id VARCHAR, blk_num VARCHAR, rep_lon FLOAT, rep_lat FLOAT);
CREATE TABLE pg.public.mt_rsdtdsp_rsdt_unified (
	lg_code VARCHAR, machiaza_id VARCHAR, blk_id VARCHAR, rsdt_id VARCHAR, rsdt2_id VARCHAR,
	rsdt_num VARCHAR, rsdt_num2 VARCHAR, rep_lon FLOAT, rep_lat FLOAT);
CREATE TABLE pg.public.mt_parcel_unified (
	lg_code VARCHAR, machiaza_id VARCHAR, prc_id VARCHAR,
	prc_num1 VARCHAR, prc_num2 VARCHAR, prc_num3 VARCHAR, rep_lon FLOAT, rep_lat FLOAT);

INSERT INTO pg.public.mt_pref_unified VALUES ('130001', '東京都', 139.6917, 35.6895);
INSERT INTO pg.public.mt_city_unified VALUES
	('131024', NULL, '中央区', NULL, 139.7720, 35.6707),
	('131016', NULL, '千代田区', NULL, 139.7536, 35.6940);
INSERT INTO pg.public.mt_town_unified VALUES
	('131024', '0003000', 0, 0, '築地', NULL, NULL, NULL, 0, 139.7720, 35.6680),
	('131016', '0002000', 0, 0, '北の丸公園', NULL, NULL, NULL, 0, 139.7530, 35.6910),
	('131016', '0001000', 1, 0, '紀尾井町', NULL, NULL, NULL, 0, 139.7350, 35.6814);
INSERT INTO pg.public.mt_rsdtdsp_blk_unified VALUES ('131016', '0001000', '001', '1', 139.7351, 35.6814);
INSERT INTO pg.public.mt_rsdtdsp_rsdt_unified VALUES ('131016', '0001000', '001', '002', NULL, '2', NULL, 139.7352, 35.6814);
INSERT INTO pg.public.mt_parcel_unified VALUES ('131016', '0002000', '000000000000010', '10', NULL, NULL, 139.7531, 35.6910);
`

// newCategoryBuildCache runs the build pipeline for the given category into a
// fresh cache file and returns a read connection to the result.
func newCategoryBuildCache(t *testing.T, category string) (string, *sql.DB) {
	t.Helper()
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), category+".duckdb")

	conn, err := duckdb.Open(path)
	if err != nil {
		t.Fatalf("open duckdb: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	if err := registerUDF(ctx, conn); err != nil {
		t.Fatalf("register UDF: %v", err)
	}
	if err := initSchema(ctx, conn); err != nil {
		t.Fatalf("init schema: %v", err)
	}
	if _, err := conn.ExecContext(ctx, "ATTACH ':memory:' AS pg"); err != nil {
		t.Fatalf("attach fake pg: %v", err)
	}
	if _, err := conn.ExecContext(ctx, fakePGSourceSQL); err != nil {
		t.Fatalf("create fake pg source: %v", err)
	}

	cfg := &Config{DBVersion: "test", EnabledPref: "13", EnabledCategory: category, EnabledPos: "true"}
	if err := buildCacheTables(ctx, conn, cfg, make(map[string]float64)); err != nil {
		t.Fatalf("buildCacheTables(%s): %v", category, err)
	}
	if _, err := conn.ExecContext(ctx, "DETACH pg"); err != nil {
		t.Fatalf("detach fake pg: %v", err)
	}
	return path, conn
}

func TestBuildCacheTables_Categories(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		category    string
		wantRsdtdsp bool
		wantParcel  bool
	}{
		{"basic", false, false},
		{"rsdtdsp", true, false},
		{"parcel", false, true},
		{"all", true, true},
	}

	for _, tt := range tests {
		t.Run("category "+tt.category, func(t *testing.T) {
			path, conn := newCategoryBuildCache(t, tt.category)

			for table, want := range map[string]bool{
				duckdb.TableRsdtdsp: tt.wantRsdtdsp,
				duckdb.TableParcel:  tt.wantParcel,
			} {
				got, err := tableExists(ctx, conn, table)
				if err != nil {
					t.Fatalf("tableExists(%s): %v", table, err)
				}
				if got != want {
					t.Errorf("table %s exists = %v, want %v", table, got, want)
				}
			}

			// Counts cover only the built categories: the residential machiaza
			// has 2 rsdtdsp rows (block-only and block+rsdt), the parcel
			// machiaza has 1 parcel row.
			wantCount := func(built bool, rows int) int {
				if built {
					return rows
				}
				return 0
			}
			var rsdtdspCount, parcelCount int
			if err := conn.QueryRowContext(ctx,
				"SELECT rsdtdsp_count, parcel_count FROM cache_machiaza WHERE machiaza_id = 1000").
				Scan(&rsdtdspCount, &parcelCount); err != nil {
				t.Fatalf("read machiaza counts: %v", err)
			}
			if want := wantCount(tt.wantRsdtdsp, 2); rsdtdspCount != want {
				t.Errorf("rsdtdsp_count = %d, want %d", rsdtdspCount, want)
			}
			if parcelCount != 0 {
				t.Errorf("parcel_count of residential machiaza = %d, want 0", parcelCount)
			}
			if err := conn.QueryRowContext(ctx,
				"SELECT parcel_count FROM cache_machiaza WHERE machiaza_id = 2000").
				Scan(&parcelCount); err != nil {
				t.Fatalf("read parcel machiaza count: %v", err)
			}
			if want := wantCount(tt.wantParcel, 1); parcelCount != want {
				t.Errorf("parcel_count = %d, want %d", parcelCount, want)
			}

			// The built cache passes the open-time checks.
			// The read-write connection must close first.
			// A read-only open cannot coexist with it.
			if err := conn.Close(); err != nil {
				t.Fatalf("close build connection: %v", err)
			}
			c, err := NewDuckDBCacheFromPath(ctx, path)
			if err != nil {
				t.Fatalf("open built cache: %v", err)
			}
			_ = c.Close()
		})
	}
}

// The ids are integers so that a lookup compares numbers and reads no string dictionary.
func TestBuildCacheTables_IDColumnsAreIntegers(t *testing.T) {
	_, conn := newCategoryBuildCache(t, "all")

	want := map[string]string{
		"cache_pref.lg_code":         "INTEGER",
		"cache_city.lg_code":         "INTEGER",
		"cache_machiaza.lg_code":     "INTEGER",
		"cache_machiaza.machiaza_id": "INTEGER",
		"cache_rsdtdsp.lg_code":      "INTEGER",
		"cache_rsdtdsp.machiaza_id":  "INTEGER",
		"cache_rsdtdsp.blk_id":       "SMALLINT",
		"cache_rsdtdsp.rsdt_id":      "SMALLINT",
		"cache_rsdtdsp.rsdt2_id":     "INTEGER",
		"cache_parcel.lg_code":       "INTEGER",
		"cache_parcel.machiaza_id":   "INTEGER",
		"cache_parcel.prc_id":        "BIGINT",
	}
	rows, err := conn.QueryContext(t.Context(), `
		SELECT table_name || '.' || column_name, data_type FROM information_schema.columns
		WHERE column_name = 'lg_code' OR column_name LIKE '%\_id' ESCAPE '\'`)
	if err != nil {
		t.Fatalf("read column types: %v", err)
	}
	defer func() { _ = rows.Close() }()
	got := map[string]string{}
	for rows.Next() {
		var column, dataType string
		if err := rows.Scan(&column, &dataType); err != nil {
			t.Fatalf("scan: %v", err)
		}
		got[column] = dataType
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate: %v", err)
	}
	if !maps.Equal(got, want) {
		t.Errorf("id column types = %v, want %v", got, want)
	}
}

// A search narrowed to a city or prefecture skips the row groups of the others
// only when the rows of each lg_code are stored together.
func TestBuildCacheTables_MachiazaSortedByID(t *testing.T) {
	_, conn := newCategoryBuildCache(t, "basic")

	var got string
	if err := conn.QueryRowContext(t.Context(),
		"SELECT list(lg_code::BIGINT * 10000000 + machiaza_id ORDER BY rowid)::VARCHAR FROM cache_machiaza").Scan(&got); err != nil {
		t.Fatalf("read machiaza order: %v", err)
	}
	if want := "[1310160001000, 1310160002000, 1310240003000]"; got != want {
		t.Errorf("lg_code and machiaza_id in stored order = %s, want %s", got, want)
	}
}
