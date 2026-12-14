package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/infra/duckdb"
	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
)

// FindCityByAddress searches cache_city by normalized_address or lg_code.
func (r *DB) FindCityByAddress(ctx context.Context, p CitySearchParams) (*CityResult, error) {
	var query string
	var args []any

	if p.LgCode != "" {
		query = `SELECT lg_code, pref, county, city, ward,
			` + coordColumns + `
			FROM cache_city WHERE lg_code = ? LIMIT 1`
		args = []any{idArg(p.LgCode)}
	} else {
		query = `SELECT lg_code, pref, county, city, ward,
			` + coordColumns + `
			FROM cache_city WHERE normalized_address = ?`
		args = []any{p.CityAddr}
		if p.PrefCode != "" && p.PrefCode != model.All {
			query += " AND pref_code = ?"
			args = append(args, p.PrefCode)
		}
		query += " LIMIT 1"
	}

	result, err := queryOne(ctx, r.db, query, args, scanCityWithAddr)
	if err != nil {
		return nil, fmt.Errorf("find city by address lgCode=%q cityAddr=%q: %w", p.LgCode, p.CityAddr, err)
	}
	return result, nil
}

// FindCityRecord searches cache_city using starts_with prefix matching.
func (r *DB) FindCityRecord(ctx context.Context, p CityRecordParams) (*CityResult, error) {
	query := `SELECT lg_code, pref, county, city, ward
		FROM cache_city WHERE starts_with(?, normalized_address)`
	args := []any{p.CityPart}

	if p.PrefCode != "" && p.PrefCode != model.All {
		query += " AND pref_code = ?"
		args = append(args, p.PrefCode)
	}
	// Cities whose names normalize alike (鹿嶋市 and 鹿島市) are told apart by
	// the spelling the address uses.
	query += ` ORDER BY length(normalized_address) DESC,
		contains(?, coalesce(county, '') || city || coalesce(ward, '')) DESC LIMIT 1`
	args = append(args, p.Address)

	result, err := queryOne(ctx, r.db, query, args, scanCityBasic)
	if err != nil {
		return nil, fmt.Errorf("find city record %q: %w", p.CityPart, err)
	}
	return result, nil
}

// FindCityRecordFuzzy returns the city of the prefecture closest to CityPart by util.EditDistance.
// SoleOneCharApart of the result tells whether the name alone identifies the city.
func (r *DB) FindCityRecordFuzzy(ctx context.Context, p CityFuzzyParams) (*CityResult, error) {
	if p.PrefCode == "" || p.PrefCode == model.All {
		return nil, nil
	}

	// dist weighs a kanji or kana as 3, so one_off compares the names character by character.
	query := `WITH written AS (SELECT ? AS name)
		SELECT lg_code, pref, county, city, ward,
			one_off AND count(*) FILTER (WHERE one_off) OVER () = 1
		FROM (
			SELECT lg_code, pref, county, city, ward,
				` + duckdb.EditDistanceFunc + `(name, normalized_address) AS dist,
				length(normalized_address) = length(name) AND len(list_filter(
					range(1, length(name) + 1),
					lambda i: name[i] != normalized_address[i])) = 1 AS one_off
			FROM cache_city, written WHERE pref_code = ?
		) t WHERE dist <= ? ORDER BY dist ASC, lg_code ASC LIMIT 1`

	args := []any{p.CityPart, p.PrefCode, p.MaxEditDistance}
	result, err := queryOne(ctx, r.db, query, args, scanCityFuzzy)
	if err != nil {
		return nil, fmt.Errorf("find city record fuzzy %q: %w", p.CityPart, err)
	}
	return result, nil
}

// maxCandidateLgCodes caps how many cities a city name may expand into, so
// that a name close to many cities cannot pull in a large machiaza scan.
const maxCandidateLgCodes = 20

// FindCandidateLgCodes returns the lg_codes of the cities closest to CityPart,
// nearest first, to scope a search with no detected code. cache_city holds one
// row per city and ward, so the lookup is cheap.
func (r *DB) FindCandidateLgCodes(ctx context.Context, p CityFuzzyParams) ([]string, error) {
	inner := "SELECT lg_code, " + editDistance + " AS dist FROM cache_city"
	args := []any{p.CityPart}

	if p.PrefCode != "" && p.PrefCode != model.All {
		inner += " WHERE pref_code = ?"
		args = append(args, p.PrefCode)
	}

	query := "SELECT lg_code FROM (" + inner +
		") t WHERE dist <= ? ORDER BY dist ASC, lg_code ASC LIMIT ?"
	args = append(args, p.MaxEditDistance, maxCandidateLgCodes)

	results, err := queryRows(ctx, r.db, query, args, maxCandidateLgCodes,
		func(rows *sql.Rows) (string, error) {
			var lgCode sql.Null[int64]
			err := rows.Scan(&lgCode)
			return scanStr(padID(lgCode, model.LgCodeLength)), err
		})
	if err != nil {
		return nil, fmt.Errorf("find candidate lg_codes %q: %w", p.CityPart, err)
	}
	return results, nil
}

// FindPrefecture searches cache_pref by pref_code.
func (r *DB) FindPrefecture(ctx context.Context, prefCode string) (*PrefectureResult, error) {
	query := `SELECT lg_code, pref FROM cache_pref WHERE pref_code = ? LIMIT 1`

	result, err := queryOne(ctx, r.db, query, []any{prefCode}, func(row *sql.Row) (PrefectureResult, error) {
		var lgCode sql.Null[int64]
		var pr PrefectureResult
		err := row.Scan(&lgCode, &pr.PrefName)
		pr.LgCode = scanStr(padID(lgCode, model.LgCodeLength))
		return pr, err
	})
	if err != nil {
		return nil, fmt.Errorf("find prefecture %q: %w", prefCode, err)
	}
	return result, nil
}

// scanCityWithAddr scans a cache_city row with coordinates into CityResult.
func scanCityWithAddr(row *sql.Row) (CityResult, error) {
	var lon, lat sql.Null[float64]
	cr, err := scanCityColumns(row, &lon, &lat)
	if err != nil {
		return CityResult{}, err
	}
	cr.Lon = scanOpt(lon)
	cr.Lat = scanOpt(lat)
	return cr, nil
}

// scanCityBasic scans a cache_city row without coordinates into CityResult.
func scanCityBasic(row *sql.Row) (CityResult, error) {
	return scanCityColumns(row)
}

// scanCityFuzzy scans a FindCityRecordFuzzy row into CityResult.
func scanCityFuzzy(row *sql.Row) (CityResult, error) {
	var sole bool
	cr, err := scanCityColumns(row, &sole)
	if err != nil {
		return CityResult{}, err
	}
	cr.SoleOneCharApart = sole
	return cr, nil
}

// scanCityColumns scans lg_code, pref, county, city and ward into CityResult,
// and any further selected columns into extra.
func scanCityColumns(row *sql.Row, extra ...any) (CityResult, error) {
	var (
		lgCode             sql.Null[int64]
		prefName           sql.Null[string]
		county, city, ward sql.Null[string]
	)
	dest := append([]any{&lgCode, &prefName, &county, &city, &ward}, extra...)
	if err := row.Scan(dest...); err != nil {
		return CityResult{}, err
	}
	return CityResult{
		LgCode: scanStr(padID(lgCode, model.LgCodeLength)),
		Pref:   scanStr(prefName),
		County: scanOpt(county),
		City:   scanStr(city),
		Ward:   scanOpt(ward),
	}, nil
}
