package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
)

// prefFilter returns a prefecture filter clause for SQL.
func prefFilter(alias, pref string) (string, error) {
	if pref == "" || pref == model.All {
		return "", nil
	}
	code, err := strconv.Atoi(pref)
	if err != nil {
		return "", fmt.Errorf("invalid prefecture code %q: %w", pref, err)
	}
	return fmt.Sprintf("AND %s.pref_code = %d", alias, code), nil
}

// Every reverse query orders by distance, then lg_code and machiaza_id, so the
// result is reproducible: several machiaza can sit on one coordinate (Kyoto
// street names, for one), and with distance alone the parallel scan decides
// which tied row LIMIT keeps.
//
// The detail tables are not also ordered by their own ids: sorting on those
// high-cardinality columns is costly, and the ties left are between rows of a
// single machiaza.

// reverseAddrColumns are the address columns every reverse result carries, in
// the order reverseBaseScan.appendAddrPtrs scans them. They always come from
// cache_machiaza, aliased b.
const reverseAddrColumns = "b.pref, b.county, b.city, b.ward, b.kyoto_st, b.oaza_cho, b.chome, b.koaza, b.machiaza_dist"

// qualifyColumns prefixes each column with a table alias.
func qualifyColumns(alias string, cols []string) string {
	out := make([]string, len(cols))
	for i, c := range cols {
		out[i] = alias + "." + c
	}
	return strings.Join(out, ", ")
}

// FindNearestBasic finds the nearest basic (town-level) addresses.
func (r *DB) FindNearestBasic(ctx context.Context, params SpatialParams) ([]ReverseBaseFields, error) {
	pf, err := prefFilter("b", params.Pref)
	if err != nil {
		return nil, err
	}
	query := nearestScan("cache_machiaza", "b",
		reverseAddrColumns+", b.rsdt_addr_flg, b.lg_code, b.machiaza_id", pf, params)

	results, err := queryRows(ctx, r.db, query, nil, params.Limit, scanBasicResult)
	if err != nil {
		return nil, err
	}
	return clearMixedRsdtAddrFlg(r, results, func(f *ReverseBaseFields) *ReverseBaseFields { return f })
}

// loadMixedMachiaza returns the machiaza, keyed by lg_code+machiaza_id, that
// ABR stores as one row per rsdt_addr_flg because 住居表示実施/非実施 coexist.
func loadMixedMachiaza(ctx context.Context, db *stmtCache) (map[string]struct{}, error) {
	keys, err := queryRows(ctx, db,
		"SELECT printf('%06d%07d', lg_code, machiaza_id) FROM cache_machiaza GROUP BY lg_code, machiaza_id HAVING count(DISTINCT rsdt_addr_flg) > 1",
		nil, 0, func(rows *sql.Rows) (string, error) {
			var k string
			return k, rows.Scan(&k)
		})
	if err != nil {
		return nil, fmt.Errorf("load mixed rsdt_addr_flg machiaza: %w", err)
	}
	mixed := make(map[string]struct{}, len(keys))
	for _, k := range keys {
		mixed[k] = struct{}{}
	}
	return mixed, nil
}

// clearMixedRsdtAddrFlg sets the rsdt_addr_flg of each result in a mixed
// machiaza to null, as the forward matcher does: the part of such
// a machiaza a parcel or a machiaza point lies in is unknown.
func clearMixedRsdtAddrFlg[T any](r *DB, results []T, base func(*T) *ReverseBaseFields) ([]T, error) {
	mixed, err := r.mixedMachiaza()
	if err != nil {
		return nil, err
	}
	for i := range results {
		f := base(&results[i])
		if _, ok := mixed[f.LgCode+f.MachiazaID]; ok {
			f.RsdtAddrFlg = nil
		}
	}
	return results, nil
}

// nearestScan selects cols, lon, lat and distance from table, nearest first.
func nearestScan(table, alias, cols, prefClause string, params SpatialParams) string {
	return fmt.Sprintf(`
		SELECT
			%[3]s,
			`+coordColumns+`,
			%[4]s AS distance
		FROM %[1]s %[2]s
		WHERE 1=1
			%[5]s
			AND %[6]s
		ORDER BY distance, %[2]s.lg_code, %[2]s.machiaza_id
		LIMIT %[7]d
	`,
		table,
		alias,
		cols,
		distanceExpr(alias, params.Lon, params.Lat),
		prefClause,
		withinRadiusExpr(alias, params.Lon, params.Lat, params.Radius),
		params.Limit,
	)
}

// nearestDetailQuery builds the query for cache_rsdtdsp or cache_parcel. It
// limits the rows before joining cache_machiaza. detailCols are in the order
// the row scanner expects.
// A mixed machiaza joins as one row per rsdt_addr_flg, which dedupeRows reduces to one.
func nearestDetailQuery(table, alias string, detailCols []string, prefClause string, params SpatialParams) string {
	cols := alias + ".lg_code, " + alias + ".machiaza_id, " + qualifyColumns(alias, detailCols)
	return fmt.Sprintf(`
		WITH nearest AS (%s)
		SELECT
			`+reverseAddrColumns+`,
			%s,
			b.rsdt_addr_flg,
			n.lg_code,
			n.machiaza_id,
			n.lon,
			n.lat,
			n.distance
		FROM nearest n
		LEFT JOIN cache_machiaza b ON n.lg_code = b.lg_code AND n.machiaza_id = b.machiaza_id
		ORDER BY n.distance, n.lg_code, n.machiaza_id
	`, nearestScan(table, alias, cols, prefClause, params), qualifyColumns("n", detailCols))
}

// dedupeRows keeps the first of the rows sharing a key.
// The cache_machiaza join of nearestDetailQuery repeats each row of a mixed
// machiaza once per rsdt_addr_flg.
// The copies differ only in that flag, which the caller then sets.
func dedupeRows[T any](rows []T, key func(*T) string) []T {
	seen := make(map[string]struct{}, len(rows))
	kept := rows[:0]
	for i := range rows {
		k := key(&rows[i])
		if _, ok := seen[k]; ok {
			continue
		}
		seen[k] = struct{}{}
		kept = append(kept, rows[i])
	}
	return kept
}

// FindNearestResidential finds the nearest residential addresses.
func (r *DB) FindNearestResidential(ctx context.Context, params SpatialParams) ([]ReverseResidentialResult, error) {
	pf, err := prefFilter("r", params.Pref)
	if err != nil {
		return nil, err
	}
	query := nearestDetailQuery("cache_rsdtdsp", "r",
		[]string{"blk_id", "rsdt_id", "rsdt2_id", "blk_num", "rsdt_num", "rsdt_num2"}, pf, params)

	results, err := queryRows(ctx, r.db, query, nil, params.Limit, scanResidentialResult)
	if err != nil {
		return nil, err
	}
	results = dedupeRows(results, func(res *ReverseResidentialResult) string {
		return res.LgCode + res.MachiazaID + keyPart(res.BlkID) + keyPart(res.RsdtID) + keyPart(res.Rsdt2ID)
	})
	// A residential address lies in the 住居表示実施 part of its machiaza.
	for i := range results {
		flg := model.RsdtAddrFlgResidential
		results[i].RsdtAddrFlg = &flg
	}
	return results, nil
}

// FindNearestParcel finds the nearest parcel addresses.
func (r *DB) FindNearestParcel(ctx context.Context, params SpatialParams) ([]ReverseParcelResult, error) {
	pf, err := prefFilter("p", params.Pref)
	if err != nil {
		return nil, err
	}
	query := nearestDetailQuery("cache_parcel", "p",
		[]string{"prc_id", "prc_num1", "prc_num2", "prc_num3"}, pf, params)

	results, err := queryRows(ctx, r.db, query, nil, params.Limit, scanParcelResult)
	if err != nil {
		return nil, err
	}
	results = dedupeRows(results, func(p *ReverseParcelResult) string {
		return p.LgCode + p.MachiazaID + keyPart(p.PrcID)
	})
	return clearMixedRsdtAddrFlg(r, results, func(p *ReverseParcelResult) *ReverseBaseFields { return &p.ReverseBaseFields })
}

// reverseBaseScan holds scan variables for the common address fields in reverse queries.
type reverseBaseScan struct {
	pref, county, city, ward       sql.Null[string]
	kyotoSt, oazaCho, chome, koaza sql.Null[string]
	machiazaDist, rsdtAddrFlg      sql.Null[string]
	lgCode, machiazaID             sql.Null[int64]
	lon, lat, distance             float64
}

// appendAddrPtrs appends scan destinations for reverseAddrColumns to dst.
func (v *reverseBaseScan) appendAddrPtrs(dst []any) []any {
	return append(dst, &v.pref, &v.county, &v.city, &v.ward, &v.kyotoSt, &v.oazaCho, &v.chome, &v.koaza, &v.machiazaDist)
}

// appendTailPtrs appends scan destinations for rsdt_addr_flg through distance to dst.
func (v *reverseBaseScan) appendTailPtrs(dst []any) []any {
	return append(dst, &v.rsdtAddrFlg, &v.lgCode, &v.machiazaID, &v.lon, &v.lat, &v.distance)
}

func (v *reverseBaseScan) build() ReverseBaseFields {
	return ReverseBaseFields{
		Pref:         scanStr(v.pref),
		County:       scanOpt(v.county),
		City:         scanStr(v.city),
		Ward:         scanOpt(v.ward),
		KyotoSt:      scanOpt(v.kyotoSt),
		OazaCho:      scanOpt(v.oazaCho),
		Chome:        scanOpt(v.chome),
		Koaza:        scanOpt(v.koaza),
		MachiazaDist: scanOpt(v.machiazaDist),
		RsdtAddrFlg:  scanOpt(v.rsdtAddrFlg),
		LgCode:       scanStr(padID(v.lgCode, model.LgCodeLength)),
		MachiazaID:   scanStr(padID(v.machiazaID, model.MachiazaIDLength)),
		Lon:          v.lon,
		Lat:          v.lat,
		Distance:     v.distance,
	}
}

func scanBasicResult(rows *sql.Rows) (ReverseBaseFields, error) {
	var v reverseBaseScan
	dest := make([]any, 0, 15)
	dest = v.appendAddrPtrs(dest)
	dest = v.appendTailPtrs(dest)
	if err := rows.Scan(dest...); err != nil {
		return ReverseBaseFields{}, err
	}
	return v.build(), nil
}

func scanResidentialResult(rows *sql.Rows) (ReverseResidentialResult, error) {
	var v reverseBaseScan
	var blkID, rsdtID, rsdt2ID sql.Null[int64]
	var blkNum, rsdtNum, rsdtNum2 sql.Null[string]
	dest := make([]any, 0, 21)
	dest = v.appendAddrPtrs(dest)
	dest = append(dest, &blkID, &rsdtID, &rsdt2ID, &blkNum, &rsdtNum, &rsdtNum2)
	dest = v.appendTailPtrs(dest)
	if err := rows.Scan(dest...); err != nil {
		return ReverseResidentialResult{}, err
	}
	return ReverseResidentialResult{
		ReverseBaseFields: v.build(),
		BlkID:             scanOpt(padID(blkID, model.BlkIDLength)),
		RsdtID:            scanOpt(padID(rsdtID, model.RsdtIDLength)),
		Rsdt2ID:           scanOpt(padID(rsdt2ID, model.Rsdt2IDLength)),
		BlkNum:            scanOpt(blkNum),
		RsdtNum:           scanOpt(rsdtNum),
		RsdtNum2:          scanOpt(rsdtNum2),
	}, nil
}

func scanParcelResult(rows *sql.Rows) (ReverseParcelResult, error) {
	var v reverseBaseScan
	var prcID sql.Null[int64]
	var prcNum1, prcNum2, prcNum3 sql.Null[string]
	dest := make([]any, 0, 19)
	dest = v.appendAddrPtrs(dest)
	dest = append(dest, &prcID, &prcNum1, &prcNum2, &prcNum3)
	dest = v.appendTailPtrs(dest)
	if err := rows.Scan(dest...); err != nil {
		return ReverseParcelResult{}, err
	}
	return ReverseParcelResult{
		ReverseBaseFields: v.build(),
		PrcID:             scanOpt(padID(prcID, model.PrcIDLength)),
		PrcNum1:           scanOpt(prcNum1),
		PrcNum2:           scanOpt(prcNum2),
		PrcNum3:           scanOpt(prcNum3),
	}, nil
}

// keyPart returns *s, or "" for nil, followed by a separator for building keys.
func keyPart(s *string) string {
	if s == nil {
		return "\x00"
	}
	return *s + "\x00"
}
