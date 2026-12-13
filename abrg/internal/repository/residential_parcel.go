package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
)

// Residential best-match queries, one per shape a ResidentialFilter can take.
// Each match clause, most specific first, appears both as a CASE arm giving its
// match level and in the WHERE filter, so its values are bound on both sides of
// the three key columns.
const (
	residentialBestMatchSelect = `
		SELECT lg_code, machiaza_id, blk_id, rsdt_id, rsdt2_id,
			blk_num, rsdt_num, rsdt_num2,
			` + coordColumns + `,
			CASE`
	residentialBestMatchFrom = ` ELSE 0 END AS match_level
		FROM cache_rsdtdsp
		WHERE lg_code = ? AND machiaza_id = ? AND blk_num = ?
			AND `
	residentialBestMatchOrder = `
		ORDER BY match_level DESC LIMIT 1`

	// Both rsdt_num and rsdt_num2 given: rsdt2, rsdt, then blk.
	residentialBestMatchRsdt2Query = residentialBestMatchSelect +
		` WHEN rsdt_num = ? AND rsdt_num2 = ? THEN 3 WHEN rsdt_num = ? AND rsdt_num2 IS NULL THEN 2 WHEN rsdt_num IS NULL AND rsdt_num2 IS NULL THEN 1` +
		residentialBestMatchFrom +
		`((rsdt_num = ? AND rsdt_num2 = ?) OR (rsdt_num = ? AND rsdt_num2 IS NULL) OR (rsdt_num IS NULL AND rsdt_num2 IS NULL))` +
		residentialBestMatchOrder

	// Only rsdt_num given: rsdt, then blk.
	residentialBestMatchRsdtQuery = residentialBestMatchSelect +
		` WHEN rsdt_num = ? AND rsdt_num2 IS NULL THEN 2 WHEN rsdt_num IS NULL AND rsdt_num2 IS NULL THEN 1` +
		residentialBestMatchFrom +
		`((rsdt_num = ? AND rsdt_num2 IS NULL) OR (rsdt_num IS NULL AND rsdt_num2 IS NULL))` +
		residentialBestMatchOrder

	// No rsdt_num: blk only.
	residentialBestMatchBlkQuery = residentialBestMatchSelect +
		` WHEN rsdt_num IS NULL AND rsdt_num2 IS NULL THEN 1` +
		residentialBestMatchFrom +
		`(rsdt_num IS NULL AND rsdt_num2 IS NULL)` +
		residentialBestMatchOrder
)

// FindResidentialBestMatch returns the most specific of the rsdt_num2, rsdt_num
// and blk_num matches with its match level, in a single query.
func (r *DB) FindResidentialBestMatch(ctx context.Context, lgCode, machiazaID string, filter ResidentialFilter) (*ResidentialBestResult, error) {
	var query string
	var args []any
	switch {
	case filter.RsdtNum != "" && filter.RsdtNum2 != "":
		query = residentialBestMatchRsdt2Query
		args = []any{
			filter.RsdtNum, filter.RsdtNum2, filter.RsdtNum,
			idArg(lgCode), idArg(machiazaID), filter.BlkNum,
			filter.RsdtNum, filter.RsdtNum2, filter.RsdtNum,
		}
	case filter.RsdtNum != "":
		query = residentialBestMatchRsdtQuery
		args = []any{filter.RsdtNum, idArg(lgCode), idArg(machiazaID), filter.BlkNum, filter.RsdtNum}
	default:
		query = residentialBestMatchBlkQuery
		args = []any{idArg(lgCode), idArg(machiazaID), filter.BlkNum}
	}

	return r.scanResidentialBestMatch(ctx, query, args)
}

// scanResidentialBestMatch runs a best-match query, returning nil if no row matches.
func (r *DB) scanResidentialBestMatch(ctx context.Context, query string, args []any) (*ResidentialBestResult, error) {
	var (
		lgCode, machiazaID     sql.Null[int64]
		blkID, rsdtID, rsdt2ID sql.Null[int64]
		blkNum, rsdtNum        sql.Null[string]
		rsdtNum2               sql.Null[string]
		lon, lat               sql.Null[float64]
		matchLevel             int
	)
	err := r.db.QueryRowContext(ctx, query, args...).Scan(
		&lgCode, &machiazaID,
		&blkID, &rsdtID, &rsdt2ID,
		&blkNum, &rsdtNum, &rsdtNum2,
		&lon, &lat,
		&matchLevel,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("scan residential best match: %w", err)
	}
	return &ResidentialBestResult{
		LgCode:     scanOpt(padID(lgCode, model.LgCodeLength)),
		MachiazaID: scanOpt(padID(machiazaID, model.MachiazaIDLength)),
		BlkID:      scanOpt(padID(blkID, model.BlkIDLength)),
		RsdtID:     scanOpt(padID(rsdtID, model.RsdtIDLength)),
		Rsdt2ID:    scanOpt(padID(rsdt2ID, model.Rsdt2IDLength)),
		BlkNum:     scanOpt(blkNum),
		RsdtNum:    scanOpt(rsdtNum),
		RsdtNum2:   scanOpt(rsdtNum2),
		Lon:        scanOpt(lon),
		Lat:        scanOpt(lat),
		MatchLevel: ResidentialMatchLevel(matchLevel),
	}, nil
}

// FindParcelExact returns the cache_parcel row matching filter exactly.
func (r *DB) FindParcelExact(ctx context.Context, lgCode, machiazaID string, filter ParcelFilter) (*ParcelResult, error) {
	query := `
		SELECT
			lg_code,
			machiaza_id,
			prc_id,
			prc_num1,
			prc_num2,
			prc_num3,
			` + coordColumns + `
		FROM cache_parcel
		WHERE lg_code = ? AND machiaza_id = ?
		AND prc_num1 = ?
	`
	args := []any{idArg(lgCode), idArg(machiazaID), filter.PrcNum1}

	if filter.PrcNum2 != "" {
		query += " AND prc_num2 = ?"
		args = append(args, filter.PrcNum2)
	} else {
		query += " AND prc_num2 IS NULL"
	}

	if filter.PrcNum3 != "" {
		query += " AND prc_num3 = ?"
		args = append(args, filter.PrcNum3)
	} else {
		query += " AND prc_num3 IS NULL"
	}

	query += " LIMIT 1"

	result, err := queryOne(ctx, r.db, query, args, scanParcelRow)
	if err != nil {
		return nil, fmt.Errorf("find parcel exact lgCode=%q machiazaID=%q prc=%q: %w", lgCode, machiazaID, filter.PrcNum1, err)
	}
	return result, nil
}

// scanParcelRow scans a cache_parcel row into ParcelResult.
func scanParcelRow(row *sql.Row) (ParcelResult, error) {
	var (
		lgCode, machiazaID sql.Null[int64]
		prcID              sql.Null[int64]
		prcNum1            sql.Null[string]
		prcNum2, prcNum3   sql.Null[string]
		lon, lat           sql.Null[float64]
	)
	if err := row.Scan(
		&lgCode, &machiazaID,
		&prcID, &prcNum1, &prcNum2, &prcNum3,
		&lon, &lat,
	); err != nil {
		return ParcelResult{}, err
	}
	return ParcelResult{
		LgCode:     scanOpt(padID(lgCode, model.LgCodeLength)),
		MachiazaID: scanOpt(padID(machiazaID, model.MachiazaIDLength)),
		PrcID:      scanOpt(padID(prcID, model.PrcIDLength)),
		PrcNum1:    scanOpt(prcNum1),
		PrcNum2:    scanOpt(prcNum2),
		PrcNum3:    scanOpt(prcNum3),
		Lon:        scanOpt(lon),
		Lat:        scanOpt(lat),
	}, nil
}

// LotMatch is how much of an address number a machiaza holds.
type LotMatch int

const (
	LotMatchNone  LotMatch = iota // no part of the number
	LotMatchFirst                 // the first part alone
	LotMatchWhole                 // the whole number
)

// ParcelLotMatch reports how much of the lot prcNum1-prcNum2 the machiaza holds as a parcel.
// An empty prcNum2 is the whole lot only for a parcel without prc_num2.
func (r *DB) ParcelLotMatch(ctx context.Context, lgCode, machiazaID, prcNum1, prcNum2 string) (LotMatch, error) {
	var match LotMatch
	err := r.db.QueryRowContext(ctx,
		`SELECT coalesce(max(CASE WHEN prc_num2 IS NOT DISTINCT FROM nullif(?, '') THEN 2 ELSE 1 END), 0)
		FROM cache_parcel WHERE lg_code = ? AND machiaza_id = ? AND prc_num1 = ?`,
		prcNum2, idArg(lgCode), idArg(machiazaID), prcNum1,
	).Scan(&match)
	if err != nil {
		return LotMatchNone, fmt.Errorf("parcel lot match lgCode=%q machiazaID=%q prc=%q-%q: %w", lgCode, machiazaID, prcNum1, prcNum2, err)
	}
	return match, nil
}

// ResidentialLotMatch reports how much of the residential number blkNum-rsdtNum the machiaza holds.
// An empty rsdtNum, or a block with no residential numbers recorded, makes the block the whole number.
func (r *DB) ResidentialLotMatch(ctx context.Context, lgCode, machiazaID, blkNum, rsdtNum string) (LotMatch, error) {
	var match LotMatch
	err := r.db.QueryRowContext(ctx,
		`SELECT CASE
			WHEN count(*) = 0 THEN 0
			WHEN ? = '' OR bool_or(rsdt_num = ?) OR NOT bool_or(rsdt_num IS NOT NULL) THEN 2
			ELSE 1 END
		FROM cache_rsdtdsp WHERE lg_code = ? AND machiaza_id = ? AND blk_num = ?`,
		rsdtNum, rsdtNum, idArg(lgCode), idArg(machiazaID), blkNum,
	).Scan(&match)
	if err != nil {
		return LotMatchNone, fmt.Errorf("residential lot match lgCode=%q machiazaID=%q blk=%q rsdt=%q: %w", lgCode, machiazaID, blkNum, rsdtNum, err)
	}
	return match, nil
}
