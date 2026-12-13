package repository

import (
	"cmp"
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strings"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/char"
	"github.com/digital-go-jp/abr-geocoder/abrg/internal/infra/duckdb"
	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
	"github.com/digital-go-jp/abr-geocoder/abrg/internal/util"
)

// basicColumns lists the cache_machiaza columns in the order scanBasicResultRow
// scans them.
const basicColumns = `normalized_address, lg_code, machiaza_id, rsdt_addr_flg,
	pref, county, city, ward, kyoto_st, oaza_cho, chome, koaza, machiaza_dist,
	has_chome, parcel_count, rsdtdsp_count, ` + coordColumns

// basicByAddressQuery holds only the equality filter on normalized_address.
// DuckDB reads idx_machiaza_normalized only when no other filter is in the WHERE clause,
// so the prefecture filter is applied in Go.
const basicByAddressQuery = "SELECT " + basicColumns + " FROM cache_machiaza WHERE normalized_address = ?"

// FindBasicByAddress returns up to params.Limit cache_machiaza rows with normalized_address params.Address in params.PrefCode,
// ordered as orderBasicResults orders them.
func (r *DB) FindBasicByAddress(ctx context.Context, params BasicSearchParams) ([]BasicResult, error) {
	results, err := queryRows(ctx, r.db, basicByAddressQuery, []any{params.Address}, params.Limit, scanBasicResultRow)
	if err != nil {
		return nil, fmt.Errorf("find basic by address %q: %w", params.Address, err)
	}
	// One address matches a few rows, and sorting them here is faster than ORDER BY in the query.
	return orderBasicResults(filterBasicByPref(results, params.PrefCode), params.Limit), nil
}

// filterBasicByPref returns the rows whose lg_code lies in prefCode, reusing the backing array of results.
func filterBasicByPref(results []BasicResult, prefCode string) []BasicResult {
	return slices.DeleteFunc(results, func(br BasicResult) bool { return !model.InPref(br.LgCode, prefCode) })
}

// orderBasicResults sorts results and returns the first limit of them.
// The order is parcel_count + rsdtdsp_count descending, machiaza_id descending, lg_code,
// then rsdt_addr_flg with null last.
func orderBasicResults(results []BasicResult, limit int) []BasicResult {
	slices.SortStableFunc(results, func(a, b BasicResult) int {
		return cmp.Or(
			cmp.Compare(b.ParcelCount+b.RsdtdspCount, a.ParcelCount+a.RsdtdspCount),
			strings.Compare(b.MachiazaID, a.MachiazaID),
			strings.Compare(a.LgCode, b.LgCode),
			compareNullLast(a.RsdtAddrFlg, b.RsdtAddrFlg),
		)
	})
	return results[:min(limit, len(results))]
}

// compareNullLast compares two optional strings, ordering nil after every value.
func compareNullLast(a, b *string) int {
	switch {
	case a == nil && b == nil:
		return 0
	case a == nil:
		return 1
	case b == nil:
		return -1
	}
	return strings.Compare(*a, *b)
}

// ChomeName returns the chome of a machiaza as ABR writes it.
// It returns nil when the cache has no such machiaza or the machiaza has no chome.
func (r *DB) ChomeName(ctx context.Context, lgCode, machiazaID string) (*string, error) {
	chome, err := queryOne(ctx, r.db,
		"SELECT chome FROM cache_machiaza WHERE lg_code = ? AND machiaza_id = ? AND chome IS NOT NULL LIMIT 1",
		[]any{idArg(lgCode), idArg(machiazaID)},
		func(row *sql.Row) (string, error) {
			var chome string
			return chome, row.Scan(&chome)
		})
	if err != nil {
		return nil, fmt.Errorf("chome name lgCode=%q machiazaID=%q: %w", lgCode, machiazaID, err)
	}
	return chome, nil
}

// MachiazaRow is what the cache records about a machiaza apart from its name.
type MachiazaRow struct {
	// ParcelCount is the number of lots filed under the machiaza.
	ParcelCount int
	// RsdtAddrFlg is nil when the machiaza has rows with either flag.
	RsdtAddrFlg *string
}

// MachiazaRow returns the record of a machiaza.
// It returns nil when the cache has no such machiaza.
func (r *DB) MachiazaRow(ctx context.Context, lgCode, machiazaID string) (*MachiazaRow, error) {
	var count sql.NullInt64
	var flg sql.NullString
	err := r.db.QueryRowContext(ctx,
		`SELECT max(parcel_count),
			CASE WHEN min(rsdt_addr_flg) = max(rsdt_addr_flg) THEN CAST(min(rsdt_addr_flg) AS VARCHAR) END
		FROM cache_machiaza WHERE lg_code = ? AND machiaza_id = ?`,
		idArg(lgCode), idArg(machiazaID),
	).Scan(&count, &flg)
	if err != nil {
		return nil, fmt.Errorf("machiaza row lgCode=%q machiazaID=%q: %w", lgCode, machiazaID, err)
	}
	if !count.Valid {
		return nil, nil
	}
	row := &MachiazaRow{ParcelCount: int(count.Int64)}
	if flg.Valid {
		row.RsdtAddrFlg = &flg.String
	}
	return row, nil
}

// narrowASCII returns s with full-width ASCII narrowed.
// It returns s itself when nothing changes.
func narrowASCII(s *string) *string {
	if s == nil {
		return nil
	}
	narrowed := char.NarrowASCII(*s)
	if narrowed == *s {
		return s
	}
	return &narrowed
}

// scanBasicResultRow scans a row matching basicColumns into a BasicResult.
func scanBasicResultRow(rows *sql.Rows) (BasicResult, error) {
	var (
		stdAddr                   sql.Null[string]
		lgCode, machiazaID        sql.Null[int64]
		rsdtAddrFlg, pref, county sql.Null[string]
		city, ward, kyotoSt       sql.Null[string]
		oazaCho, chome, koaza     sql.Null[string]
		machiazaDist              sql.Null[string]
		hasChome                  sql.NullBool
		parcelCount, rsdtdspCount sql.NullInt64
		lon, lat                  sql.Null[float64]
	)
	if err := rows.Scan(
		&stdAddr, &lgCode, &machiazaID, &rsdtAddrFlg,
		&pref, &county, &city, &ward, &kyotoSt, &oazaCho, &chome, &koaza, &machiazaDist,
		&hasChome, &parcelCount, &rsdtdspCount,
		&lon, &lat,
	); err != nil {
		return BasicResult{}, err
	}
	abrNames := model.MachiazaNames{
		KyotoSt:      scanOpt(kyotoSt),
		OazaCho:      scanOpt(oazaCho),
		Chome:        scanOpt(chome),
		Koaza:        scanOpt(koaza),
		MachiazaDist: scanOpt(machiazaDist),
	}
	return BasicResult{
		NormalizedAddress: scanStr(stdAddr),
		LgCode:            scanStr(padID(lgCode, model.LgCodeLength)),
		MachiazaID:        scanStr(padID(machiazaID, model.MachiazaIDLength)),
		RsdtAddrFlg:       scanOpt(rsdtAddrFlg),
		Pref:              scanStr(pref),
		County:            scanOpt(county),
		City:              scanStr(city),
		Ward:              scanOpt(ward),
		KyotoSt:           narrowASCII(abrNames.KyotoSt),
		OazaCho:           narrowASCII(abrNames.OazaCho),
		Chome:             narrowASCII(abrNames.Chome),
		Koaza:             narrowASCII(abrNames.Koaza),
		MachiazaDist:      narrowASCII(abrNames.MachiazaDist),
		ABRNames:          abrNames,
		HasChome:          hasChome.Valid && hasChome.Bool,
		ParcelCount:       int(parcelCount.Int64),
		RsdtdspCount:      int(rsdtdspCount.Int64),
		Lon:               scanOpt(lon),
		Lat:               scanOpt(lat),
	}, nil
}

// editDistance is the distance from an address given as a parameter to the normalized_address of the row.
const editDistance = duckdb.EditDistanceFunc + "(?, normalized_address)"

// The Levenshtein search fetches max(Limit*sqlLimitMultiplier, minSQLLimit) candidates.
const (
	sqlLimitMultiplier = 10

	minSQLLimit = 10
)

// FindBasicByLevenshtein returns the cache_machiaza rows
// within util.MaxEditDistance of p.SearchAddr by util.EditDistance, nearest first.
func (r *DB) FindBasicByLevenshtein(ctx context.Context, p LevenshteinParams) ([]BasicResult, error) {
	maxEditDist := util.MaxEditDistance(len(p.SearchAddr))

	// editdist3 counts every character as 1, so it is a cheap lower bound of the distance.
	// Both sides are given in full-size kana, as util.EditDistance reads them.
	// CASE makes DuckDB call the Go function only for the rows that pass the bound.
	query := "SELECT " + basicColumns + " FROM cache_machiaza" +
		" WHERE CASE WHEN editdist3(?, translate(normalized_address, '" + util.SmallKana + "', '" + util.FullSizeKanaOf + "')) <= ?" +
		" THEN " + editDistance + " <= ? ELSE false END"
	args := []any{util.WithFullSizeKana(p.SearchAddr), maxEditDist, p.SearchAddr, maxEditDist}

	if p.MachiazaID != "" && p.LgCode != "" {
		if p.MachiazaID == model.UnknownMachiazaID {
			query += " AND lg_code = ?"
			args = append(args, idArg(p.LgCode))
		} else {
			query += " AND lg_code = ? AND machiaza_id // 1000 = ? // 1000"
			args = append(args, idArg(p.LgCode), idArg(p.MachiazaID))
			if chomeFilter, chomeArg := extractChomeFilter(p.SearchAddr); chomeFilter != "" {
				query += chomeFilter
				args = append(args, chomeArg)
			}
		}
	} else if p.LgCode != "" {
		query += " AND lg_code = ?"
		args = append(args, idArg(p.LgCode))
	} else if p.PrefCode != "" && p.PrefCode != model.All {
		query += " AND pref_code = ?"
		args = append(args, p.PrefCode)
	} else if len(p.LgCodes) > 0 {
		// With no single code, search the cities whose names are closest. The
		// distance over the whole address still ranks the rows.
		//
		// The codes go through cache_city so that DuckDB builds a semi-join and
		// narrows the scan before editdist3. A bare IN list becomes a scan filter,
		// computing the distance for every machiaza in the country first.
		query += " AND lg_code IN (SELECT lg_code FROM cache_city WHERE lg_code IN (?" +
			strings.Repeat(", ?", len(p.LgCodes)-1) + "))"
		for _, lgCode := range p.LgCodes {
			args = append(args, idArg(lgCode))
		}
	}

	sqlLimit := max(p.Limit*sqlLimitMultiplier, minSQLLimit)
	query += " ORDER BY " + editDistance + " ASC, normalized_address ASC, lg_code, machiaza_id, rsdt_addr_flg LIMIT ?"
	args = append(args, p.SearchAddr, sqlLimit)

	results, err := queryRows(ctx, r.db, query, args, sqlLimit, scanBasicResultRow)
	if err != nil {
		return nil, fmt.Errorf("find basic by levenshtein %q: %w", p.SearchAddr, err)
	}
	return results, nil
}

// extractChomeFilter returns a clause and its argument matching the chome given
// by the digits before "@:", as in "久保田1@:23", or an empty clause if there is none.
func extractChomeFilter(searchAddr string) (string, int) {
	idx := strings.Index(searchAddr, "@:")
	if idx <= 0 {
		return "", 0
	}
	digits := util.ExtractChomeDigits(searchAddr[:idx])
	if digits == "" {
		return "", 0
	}
	chomeNum, ok := model.ParseChomeNumber(digits)
	if !ok {
		return "", 0
	}
	return " AND machiaza_id % 1000 = ?", chomeNum
}

// FindBasicByPrefix searches cache_machiaza where the DB address is a prefix of baseAddr.
func (r *DB) FindBasicByPrefix(ctx context.Context, p PrefixParams) ([]BasicResult, error) {
	query := "SELECT " + basicColumns + " FROM cache_machiaza WHERE ? LIKE normalized_address || '%'"
	args := []any{p.BaseAddr}

	if p.PrefCode != "" && p.PrefCode != model.All {
		query += " AND pref_code = ?"
		args = append(args, p.PrefCode)
	}

	query += " ORDER BY length(normalized_address) DESC, lg_code, machiaza_id, rsdt_addr_flg LIMIT ?"
	args = append(args, p.Limit)

	results, err := queryRows(ctx, r.db, query, args, p.Limit, scanBasicResultRow)
	if err != nil {
		return nil, fmt.Errorf("find basic by prefix %q: %w", p.BaseAddr, err)
	}
	return results, nil
}
