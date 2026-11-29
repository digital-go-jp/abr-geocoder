package repository

import (
	"context"
	"strings"
	"testing"

	"github.com/digital-go-jp/abr-geocoder/common/duck"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
	"github.com/digital-go-jp/abr-geocoder/abrg/internal/schema"
)

// The tests in this file run the residential and parcel queries against an
// in-memory DuckDB with hand-inserted rows, because the quickstart cache has no
// cache_rsdtdsp or cache_parcel.

const (
	fixtureLgCode     = "131016"
	fixtureMachiazaID = "0001000"
)

// createCategoryTablesSQL mirrors the tables the CTAS statements in cache/sql.go
// build, which schema.InitSchemaSQL does not create.
const createCategoryTablesSQL = `
CREATE TABLE cache_rsdtdsp (
	pref_code SMALLINT,
	lg_code CHAR(6),
	machiaza_id CHAR(7),
	blk_id CHAR(3),
	rsdt_id CHAR(3),
	rsdt2_id CHAR(5),
	blk_num VARCHAR,
	rsdt_num VARCHAR,
	rsdt_num2 VARCHAR,
	lon FLOAT,
	lat FLOAT
);
CREATE TABLE cache_parcel (
	pref_code SMALLINT,
	lg_code CHAR(6),
	machiaza_id CHAR(7),
	prc_id CHAR(15),
	prc_num1 VARCHAR,
	prc_num2 VARCHAR,
	prc_num3 VARCHAR,
	lon FLOAT,
	lat FLOAT
);
`

func newFixtureRepo(t *testing.T) *DB {
	t.Helper()
	ctx := context.Background()

	db, err := duck.Open("")
	if err != nil {
		t.Fatalf("open in-memory duckdb: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	initSQL, err := schema.InitSchemaSQL()
	if err != nil {
		t.Fatalf("generate schema SQL: %v", err)
	}
	if _, err := db.ExecContext(ctx, initSQL); err != nil {
		t.Fatalf("init schema: %v", err)
	}
	if _, err := db.ExecContext(ctx, createCategoryTablesSQL); err != nil {
		t.Fatalf("create category tables: %v", err)
	}

	fixtures := []string{
		`INSERT INTO cache_machiaza
			(pref_code, lg_code, machiaza_id, rsdt_addr_flg, pref, county, city, ward,
			 kyoto_st, oaza_cho, chome, koaza, machiaza_dist, wake_num_flg,
			 normalized_address, has_chome, parcel_count, rsdtdsp_count, lon, lat)
		 VALUES (13, '131016', '0001000', 1, '東京都', NULL, '千代田区', NULL,
			 NULL, '紀尾井町', NULL, NULL, NULL, 0,
			 '1000代田区紀尾井町', FALSE, 3, 3, 139.7350, 35.6814)`,
		// Block-only row, then rows with rsdt_num and rsdt_num2, each slightly
		// farther from the fixture point so distance ordering is deterministic.
		`INSERT INTO cache_rsdtdsp
			(pref_code, lg_code, machiaza_id, blk_id, rsdt_id, rsdt2_id, blk_num, rsdt_num, rsdt_num2, lon, lat)
		 VALUES
			(13, '131016', '0001000', '001', NULL, NULL, '1', NULL, NULL, 139.7351, 35.6814),
			(13, '131016', '0001000', '001', '002', NULL, '1', '2', NULL, 139.7352, 35.6814),
			(13, '131016', '0001000', '001', '002', '00003', '1', '2', '3', 139.7353, 35.6814)`,
		`INSERT INTO cache_parcel
			(pref_code, lg_code, machiaza_id, prc_id, prc_num1, prc_num2, prc_num3, lon, lat)
		 VALUES
			(13, '131016', '0001000', '000000010', '10', NULL, NULL, 139.7351, 35.6814),
			(13, '131016', '0001000', '000000010000002', '10', '2', NULL, 139.7352, 35.6814),
			(13, '131016', '0001000', '000000010000002000003', '10', '2', '3', 139.7353, 35.6814)`,
	}
	for _, stmt := range fixtures {
		if _, err := db.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("insert fixture: %v", err)
		}
	}

	return NewRepository(db)
}

func strVal(p *string) string {
	if p == nil {
		return "<nil>"
	}
	return *p
}

func TestFindResidentialBestMatch_Fixture(t *testing.T) {
	repo := newFixtureRepo(t)
	ctx := context.Background()

	t.Run("block only filter matches block row", func(t *testing.T) {
		result, err := repo.FindResidentialBestMatch(ctx, fixtureLgCode, fixtureMachiazaID, ResidentialFilter{BlkNum: "1"})
		if err != nil {
			t.Fatalf("FindResidentialBestMatch() error = %v", err)
		}
		if result == nil {
			t.Fatal("FindResidentialBestMatch() = nil, want block row")
		}
		if result.MatchLevel != MatchLevelBlk {
			t.Errorf("MatchLevel = %d, want %d", result.MatchLevel, MatchLevelBlk)
		}
		if strVal(result.BlkID) != "001" || strVal(result.BlkNum) != "1" {
			t.Errorf("BlkID/BlkNum = %s/%s, want 001/1", strVal(result.BlkID), strVal(result.BlkNum))
		}
		if result.RsdtID != nil || result.RsdtNum != nil || result.Rsdt2ID != nil || result.RsdtNum2 != nil {
			t.Errorf("rsdt fields = %s/%s/%s/%s, want all nil",
				strVal(result.RsdtID), strVal(result.RsdtNum), strVal(result.Rsdt2ID), strVal(result.RsdtNum2))
		}
		if result.Lon == nil || result.Lat == nil || !storedFloat(*result.Lon, 139.7351) || !storedFloat(*result.Lat, 35.6814) {
			t.Errorf("Lon/Lat = %v/%v, want %v/%v", result.Lon, result.Lat, float64(float32(139.7351)), float64(float32(35.6814)))
		}
	})

	t.Run("rsdt_num filter prefers rsdt row over block row", func(t *testing.T) {
		result, err := repo.FindResidentialBestMatch(ctx, fixtureLgCode, fixtureMachiazaID, ResidentialFilter{BlkNum: "1", RsdtNum: "2"})
		if err != nil {
			t.Fatalf("FindResidentialBestMatch() error = %v", err)
		}
		if result == nil {
			t.Fatal("FindResidentialBestMatch() = nil, want rsdt row")
		}
		if result.MatchLevel != MatchLevelRsdt {
			t.Errorf("MatchLevel = %d, want %d", result.MatchLevel, MatchLevelRsdt)
		}
		if strVal(result.RsdtID) != "002" || strVal(result.RsdtNum) != "2" {
			t.Errorf("RsdtID/RsdtNum = %s/%s, want 002/2", strVal(result.RsdtID), strVal(result.RsdtNum))
		}
		if result.Rsdt2ID != nil || result.RsdtNum2 != nil {
			t.Errorf("Rsdt2ID/RsdtNum2 = %s/%s, want nil", strVal(result.Rsdt2ID), strVal(result.RsdtNum2))
		}
	})

	t.Run("rsdt_num2 filter prefers full match", func(t *testing.T) {
		result, err := repo.FindResidentialBestMatch(ctx, fixtureLgCode, fixtureMachiazaID, ResidentialFilter{BlkNum: "1", RsdtNum: "2", RsdtNum2: "3"})
		if err != nil {
			t.Fatalf("FindResidentialBestMatch() error = %v", err)
		}
		if result == nil {
			t.Fatal("FindResidentialBestMatch() = nil, want rsdt2 row")
		}
		if result.MatchLevel != MatchLevelRsdt2 {
			t.Errorf("MatchLevel = %d, want %d", result.MatchLevel, MatchLevelRsdt2)
		}
		if strVal(result.Rsdt2ID) != "00003" || strVal(result.RsdtNum2) != "3" {
			t.Errorf("Rsdt2ID/RsdtNum2 = %s/%s, want 00003/3", strVal(result.Rsdt2ID), strVal(result.RsdtNum2))
		}
	})

	t.Run("unknown block number returns nil", func(t *testing.T) {
		result, err := repo.FindResidentialBestMatch(ctx, fixtureLgCode, fixtureMachiazaID, ResidentialFilter{BlkNum: "9"})
		if err != nil {
			t.Fatalf("FindResidentialBestMatch() error = %v", err)
		}
		if result != nil {
			t.Errorf("FindResidentialBestMatch() = %+v, want nil", result)
		}
	})

	t.Run("other machiaza returns nil", func(t *testing.T) {
		result, err := repo.FindResidentialBestMatch(ctx, fixtureLgCode, "9999999", ResidentialFilter{BlkNum: "1"})
		if err != nil {
			t.Fatalf("FindResidentialBestMatch() error = %v", err)
		}
		if result != nil {
			t.Errorf("FindResidentialBestMatch() = %+v, want nil", result)
		}
	})
}

func TestFindParcelExact_Fixture(t *testing.T) {
	repo := newFixtureRepo(t)
	ctx := context.Background()

	t.Run("prc_num1 only matches row with NULL rest", func(t *testing.T) {
		result, err := repo.FindParcelExact(ctx, fixtureLgCode, fixtureMachiazaID, ParcelFilter{PrcNum1: "10"})
		if err != nil {
			t.Fatalf("FindParcelExact() error = %v", err)
		}
		if result == nil {
			t.Fatal("FindParcelExact() = nil, want prc_num1-only row")
		}
		if strVal(result.PrcID) != "000000010" || strVal(result.PrcNum1) != "10" {
			t.Errorf("PrcID/PrcNum1 = %s/%s, want 000000010/10", strVal(result.PrcID), strVal(result.PrcNum1))
		}
		if result.PrcNum2 != nil || result.PrcNum3 != nil {
			t.Errorf("PrcNum2/PrcNum3 = %s/%s, want nil", strVal(result.PrcNum2), strVal(result.PrcNum3))
		}
		if result.Lon == nil || result.Lat == nil || !storedFloat(*result.Lon, 139.7351) || !storedFloat(*result.Lat, 35.6814) {
			t.Errorf("Lon/Lat = %v/%v, want %v/%v", result.Lon, result.Lat, float64(float32(139.7351)), float64(float32(35.6814)))
		}
	})

	t.Run("prc_num2 filter matches two-part row", func(t *testing.T) {
		result, err := repo.FindParcelExact(ctx, fixtureLgCode, fixtureMachiazaID, ParcelFilter{PrcNum1: "10", PrcNum2: "2"})
		if err != nil {
			t.Fatalf("FindParcelExact() error = %v", err)
		}
		if result == nil {
			t.Fatal("FindParcelExact() = nil, want two-part row")
		}
		if strVal(result.PrcNum2) != "2" || result.PrcNum3 != nil {
			t.Errorf("PrcNum2/PrcNum3 = %s/%s, want 2/nil", strVal(result.PrcNum2), strVal(result.PrcNum3))
		}
	})

	t.Run("prc_num3 filter matches three-part row", func(t *testing.T) {
		result, err := repo.FindParcelExact(ctx, fixtureLgCode, fixtureMachiazaID, ParcelFilter{PrcNum1: "10", PrcNum2: "2", PrcNum3: "3"})
		if err != nil {
			t.Fatalf("FindParcelExact() error = %v", err)
		}
		if result == nil {
			t.Fatal("FindParcelExact() = nil, want three-part row")
		}
		if strVal(result.PrcNum3) != "3" {
			t.Errorf("PrcNum3 = %s, want 3", strVal(result.PrcNum3))
		}
	})

	t.Run("unknown parcel number returns nil", func(t *testing.T) {
		result, err := repo.FindParcelExact(ctx, fixtureLgCode, fixtureMachiazaID, ParcelFilter{PrcNum1: "99"})
		if err != nil {
			t.Fatalf("FindParcelExact() error = %v", err)
		}
		if result != nil {
			t.Errorf("FindParcelExact() = %+v, want nil", result)
		}
	})

	// A lot that exists only with a third part does not answer a two-part lookup.
	t.Run("two-part filter does not match three-part row", func(t *testing.T) {
		if _, err := repo.db.ExecContext(ctx, `INSERT INTO cache_parcel
			(pref_code, lg_code, machiaza_id, prc_id, prc_num1, prc_num2, prc_num3, lon, lat)
			VALUES (13, '131016', '0001000', '000000020000001000005', '20', '1', '5', 139.7354, 35.6814)`); err != nil {
			t.Fatalf("insert fixture: %v", err)
		}
		result, err := repo.FindParcelExact(ctx, fixtureLgCode, fixtureMachiazaID, ParcelFilter{PrcNum1: "20", PrcNum2: "1"})
		if err != nil {
			t.Fatalf("FindParcelExact() error = %v", err)
		}
		if result != nil {
			t.Errorf("FindParcelExact() = %+v, want nil", result)
		}
	})
}

func TestFindNearestResidential_Fixture(t *testing.T) {
	repo := newFixtureRepo(t)
	ctx := context.Background()

	results, err := repo.FindNearestResidential(ctx, SpatialParams{Lon: 139.7350, Lat: 35.6814, Limit: 3, Radius: 1000})
	if err != nil {
		t.Fatalf("FindNearestResidential() error = %v", err)
	}
	if len(results) != 3 {
		t.Fatalf("FindNearestResidential() returned %d results, want 3", len(results))
	}

	// Ordered by distance: block-only row is closest.
	first := results[0]
	if first.LgCode != fixtureLgCode || first.MachiazaID != fixtureMachiazaID {
		t.Errorf("first LgCode/MachiazaID = %q/%q, want %q/%q", first.LgCode, first.MachiazaID, fixtureLgCode, fixtureMachiazaID)
	}
	if !storedFloat(first.Lon, 139.7351) || !storedFloat(first.Lat, 35.6814) {
		t.Errorf("first Lon/Lat = %v/%v, want %v/%v", first.Lon, first.Lat, float64(float32(139.7351)), float64(float32(35.6814)))
	}
	if strVal(first.BlkNum) != "1" || first.RsdtNum != nil || first.RsdtNum2 != nil {
		t.Errorf("first BlkNum/RsdtNum/RsdtNum2 = %s/%s/%s, want 1/nil/nil",
			strVal(first.BlkNum), strVal(first.RsdtNum), strVal(first.RsdtNum2))
	}
	// Base fields come from the cache_machiaza LEFT JOIN.
	if first.Pref != "東京都" || first.City != "千代田区" || strVal(first.OazaCho) != "紀尾井町" {
		t.Errorf("first Pref/City/OazaCho = %q/%q/%s, want 東京都/千代田区/紀尾井町", first.Pref, first.City, strVal(first.OazaCho))
	}
	if first.County != nil || first.Ward != nil {
		t.Errorf("first County/Ward = %s/%s, want nil", strVal(first.County), strVal(first.Ward))
	}
	if strVal(first.RsdtAddrFlg) != "1" {
		t.Errorf("first RsdtAddrFlg = %s, want 1", strVal(first.RsdtAddrFlg))
	}

	last := results[2]
	if strVal(last.RsdtNum2) != "3" {
		t.Errorf("last RsdtNum2 = %s, want 3 (farthest fixture row)", strVal(last.RsdtNum2))
	}
	if !(results[0].Distance <= results[1].Distance && results[1].Distance <= results[2].Distance) {
		t.Errorf("distances not ascending: %f, %f, %f", results[0].Distance, results[1].Distance, results[2].Distance)
	}

	t.Run("point beyond radius returns empty", func(t *testing.T) {
		results, err := repo.FindNearestResidential(ctx, SpatialParams{Lon: 135.5023, Lat: 34.6937, Limit: 3, Radius: 1000})
		if err != nil {
			t.Fatalf("FindNearestResidential() error = %v", err)
		}
		if len(results) != 0 {
			t.Errorf("FindNearestResidential() returned %d results, want 0", len(results))
		}
	})

	t.Run("prefecture filter mismatch returns empty", func(t *testing.T) {
		results, err := repo.FindNearestResidential(ctx, SpatialParams{Lon: 139.7350, Lat: 35.6814, Limit: 3, Pref: "14", Radius: 1000})
		if err != nil {
			t.Fatalf("FindNearestResidential() error = %v", err)
		}
		if len(results) != 0 {
			t.Errorf("FindNearestResidential() returned %d results, want 0", len(results))
		}
	})
}

func TestFindNearestParcel_Fixture(t *testing.T) {
	repo := newFixtureRepo(t)
	ctx := context.Background()

	results, err := repo.FindNearestParcel(ctx, SpatialParams{Lon: 139.7350, Lat: 35.6814, Limit: 3, Radius: 1000})
	if err != nil {
		t.Fatalf("FindNearestParcel() error = %v", err)
	}
	if len(results) != 3 {
		t.Fatalf("FindNearestParcel() returned %d results, want 3", len(results))
	}

	first := results[0]
	if !storedFloat(first.Lon, 139.7351) || !storedFloat(first.Lat, 35.6814) {
		t.Errorf("first Lon/Lat = %v/%v, want %v/%v", first.Lon, first.Lat, float64(float32(139.7351)), float64(float32(35.6814)))
	}
	if strVal(first.PrcNum1) != "10" || first.PrcNum2 != nil || first.PrcNum3 != nil {
		t.Errorf("first PrcNum1/2/3 = %s/%s/%s, want 10/nil/nil",
			strVal(first.PrcNum1), strVal(first.PrcNum2), strVal(first.PrcNum3))
	}
	if first.Pref != "東京都" || first.City != "千代田区" || strVal(first.OazaCho) != "紀尾井町" {
		t.Errorf("first Pref/City/OazaCho = %q/%q/%s, want 東京都/千代田区/紀尾井町", first.Pref, first.City, strVal(first.OazaCho))
	}

	last := results[2]
	if strVal(last.PrcNum3) != "3" {
		t.Errorf("last PrcNum3 = %s, want 3 (farthest fixture row)", strVal(last.PrcNum3))
	}
	if !(results[0].Distance <= results[1].Distance && results[1].Distance <= results[2].Distance) {
		t.Errorf("distances not ascending: %f, %f, %f", results[0].Distance, results[1].Distance, results[2].Distance)
	}

	t.Run("point beyond radius returns empty", func(t *testing.T) {
		results, err := repo.FindNearestParcel(ctx, SpatialParams{Lon: 135.5023, Lat: 34.6937, Limit: 3, Radius: 1000})
		if err != nil {
			t.Fatalf("FindNearestParcel() error = %v", err)
		}
		if len(results) != 0 {
			t.Errorf("FindNearestParcel() returned %d results, want 0", len(results))
		}
	})

	t.Run("prefecture filter mismatch returns empty", func(t *testing.T) {
		results, err := repo.FindNearestParcel(ctx, SpatialParams{Lon: 139.7350, Lat: 35.6814, Limit: 3, Pref: "14", Radius: 1000})
		if err != nil {
			t.Fatalf("FindNearestParcel() error = %v", err)
		}
		if len(results) != 0 {
			t.Errorf("FindNearestParcel() returned %d results, want 0", len(results))
		}
	})
}

// TestBasicByAddressQueryUsesIndex guards the lookup against falling back to a
// scan of the whole cache_machiaza, which leaves the results unchanged.
// The rows span every prefecture: when all rows share one pref_code, DuckDB
// drops the pref_code filter by its statistics and reads the index anyway.
func TestBasicByAddressQueryUsesIndex(t *testing.T) {
	ctx := context.Background()
	repo := newFixtureRepo(t)
	if _, err := repo.db.ExecContext(ctx, `INSERT INTO cache_machiaza
		(pref_code, lg_code, machiaza_id, rsdt_addr_flg, normalized_address, parcel_count, rsdtdsp_count)
		SELECT i % 47 + 1, '131016', lpad(i::VARCHAR, 7, '0'), 0, '町' || i, 0, 0 FROM range(10000) t(i)`); err != nil {
		t.Fatalf("insert rows: %v", err)
	}
	indexSQL, err := schema.GetCreateIndexesSQL()
	if err != nil {
		t.Fatalf("generate index SQL: %v", err)
	}
	if _, err := repo.db.ExecContext(ctx, indexSQL); err != nil {
		t.Fatalf("create indexes: %v", err)
	}

	for _, prefCode := range []string{"13", model.All} {
		t.Run("pref "+prefCode, func(t *testing.T) {
			query, args := basicByAddressQuery(BasicSearchParams{Address: "町12", PrefCode: prefCode, Limit: 5})
			var key, plan string
			if err := repo.db.QueryRowContext(ctx, "EXPLAIN ANALYZE "+query, args...).Scan(&key, &plan); err != nil {
				t.Fatalf("explain %s: %v", query, err)
			}
			if !strings.Contains(plan, "Index Scan") {
				t.Errorf("plan has no index scan:\n%s", plan)
			}
		})
	}
}

// TestFindNearest_MixedRsdtAddrFlg covers a machiaza where 住居表示実施/非実施
// coexist, which ABR stores as one row per rsdt_addr_flg.
// Each reverse result is one row, with the flag the forward matcher reports:
// 1 for a residential address, null for a parcel or the machiaza itself.
func TestFindNearest_MixedRsdtAddrFlg(t *testing.T) {
	ctx := context.Background()
	repo := newFixtureRepo(t)
	const lon, lat = 139.8000, 35.7000
	stmts := []string{
		`INSERT INTO cache_machiaza
			(pref_code, lg_code, machiaza_id, rsdt_addr_flg, pref, city, oaza_cho, normalized_address, parcel_count, rsdtdsp_count, lon, lat)
		 VALUES
			(13, '131016', '0002000', 0, '東京都', '千代田区', '混在町', '1000代田区混在町', 1, 0, NULL, NULL),
			(13, '131016', '0002000', 1, '東京都', '千代田区', '混在町', '1000代田区混在町', 0, 1, 139.8000, 35.7000)`,
		`INSERT INTO cache_rsdtdsp
			(pref_code, lg_code, machiaza_id, blk_id, rsdt_id, blk_num, rsdt_num, lon, lat)
		 VALUES (13, '131016', '0002000', '001', '001', '1', '1', 139.8000, 35.7000)`,
		`INSERT INTO cache_parcel
			(pref_code, lg_code, machiaza_id, prc_id, prc_num1, lon, lat)
		 VALUES (13, '131016', '0002000', '000000001', '1', 139.8000, 35.7000)`,
	}
	for _, stmt := range stmts {
		if _, err := repo.db.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("insert fixture: %v", err)
		}
	}
	params := SpatialParams{Lon: lon, Lat: lat, Limit: 1, Radius: 1000}

	tests := []struct {
		name    string
		find    func() ([]ReverseBaseFields, error)
		wantFlg string
	}{
		{"residential", func() ([]ReverseBaseFields, error) {
			rs, err := repo.FindNearestResidential(ctx, params)
			return baseFields(rs, func(r ReverseResidentialResult) ReverseBaseFields { return r.ReverseBaseFields }), err
		}, "1"},
		{"parcel", func() ([]ReverseBaseFields, error) {
			rs, err := repo.FindNearestParcel(ctx, params)
			return baseFields(rs, func(r ReverseParcelResult) ReverseBaseFields { return r.ReverseBaseFields }), err
		}, "<nil>"},
		{"basic", func() ([]ReverseBaseFields, error) {
			return repo.FindNearestBasic(ctx, params)
		}, "<nil>"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results, err := tt.find()
			if err != nil {
				t.Fatalf("error = %v", err)
			}
			if len(results) != 1 {
				t.Fatalf("returned %d results, want 1", len(results))
			}
			got := results[0]
			if got.MachiazaID != "0002000" || strVal(got.OazaCho) != "混在町" {
				t.Errorf("MachiazaID/OazaCho = %q/%s, want 0002000/混在町", got.MachiazaID, strVal(got.OazaCho))
			}
			if strVal(got.RsdtAddrFlg) != tt.wantFlg {
				t.Errorf("RsdtAddrFlg = %s, want %s", strVal(got.RsdtAddrFlg), tt.wantFlg)
			}
		})
	}
}

func baseFields[T any](rs []T, base func(T) ReverseBaseFields) []ReverseBaseFields {
	out := make([]ReverseBaseFields, len(rs))
	for i, r := range rs {
		out[i] = base(r)
	}
	return out
}
