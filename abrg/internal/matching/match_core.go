// Package matching implements the address matching pipeline: normalization,
// prefecture and machiaza detection, two-stage residential/parcel search,
// Levenshtein fallback, and result assembly.
package matching

import (
	"context"
	"fmt"
	"time"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/matching/unmatched"
	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
	"github.com/digital-go-jp/abr-geocoder/abrg/internal/normalize"
	"github.com/digital-go-jp/abr-geocoder/abrg/internal/util"
)

// Match processes an address and returns matching results against ABR data.
func (n *Impl) Match(ctx context.Context, query model.MatchQuery) (*model.MatchResponse, error) {
	startTime := time.Now()

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if query.Limit <= 0 {
		query.Limit = 1
	}

	results, err := n.normalizeAddress(ctx, query)
	if err != nil {
		return nil, err
	}
	for i := range results {
		results[i].RestoreABRNames()
	}

	return &model.MatchResponse{
		Type:  "MatchResult",
		Query: query,
		ResultInfo: model.ResultInfo{
			Count:      len(results),
			Limit:      query.Limit,
			DurationMs: util.DurationMs(time.Since(startTime)),
		},
		Features: results,
	}, nil
}

// normalizeAddress normalizes an address based on the category level.
func (n *Impl) normalizeAddress(ctx context.Context, query model.MatchQuery) ([]model.MatchedResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if !query.Category.Known() {
		return nil, fmt.Errorf("%w: %s", ErrUnknownCategory, query.Category)
	}

	normalizedAddr, err := normalize.BasicNormalizeInput(query.Address)
	if err != nil {
		return nil, err
	}
	form := addressForm{NumberBeforeBan: normalize.NumberBeforeBan(normalizedAddr)}
	normalizedAddr, form.Type = normalize.NormalizeBasicNormalized(normalizedAddr)
	normalizedAddr = n.insertCounty(normalizedAddr)

	results, err := n.matchWithWardExpansion(ctx, query, normalizedAddr, form)
	if err != nil {
		return nil, err
	}

	withoutMubanchi, err := n.tryWithoutMubanchi(ctx, query, normalizedAddr, form, results)
	if err != nil {
		return nil, err
	}
	if withoutMubanchi != nil {
		return withoutMubanchi, nil
	}

	numberedKoaza, err := n.tryNumberedKoazaForms(ctx, query, normalizedAddr, form, results)
	if err != nil {
		return nil, err
	}
	if numberedKoaza != nil {
		return numberedKoaza, nil
	}

	chiwari, err := n.tryChiwariForms(ctx, query, normalizedAddr, form, results)
	if err != nil {
		return nil, err
	}
	if chiwari != nil {
		return chiwari, nil
	}

	afterChomeSplit, err := n.tryAfterChomeSplit(ctx, query, normalizedAddr, form, results)
	if err != nil {
		return nil, err
	}
	if afterChomeSplit != nil {
		return afterChomeSplit, nil
	}
	return results, nil
}

// matchWithWardExpansion matches a normalized address, retrying a ward-only
// address (e.g. "中区本町") with each city that has such a ward when that
// matches more strongly.
func (n *Impl) matchWithWardExpansion(ctx context.Context, query model.MatchQuery, normalizedAddr string, form addressForm) ([]model.MatchedResult, error) {
	results, err := n.matchNormalized(ctx, query, normalizedAddr, form, false)
	if err != nil {
		return nil, err
	}

	expanded, err := n.tryWardExpansion(ctx, query, normalizedAddr, form, results)
	if err != nil {
		return nil, err
	}
	if expanded != nil {
		return expanded, nil
	}

	// A designated city named without its ward (e.g. "熊本市上熊本") stops at
	// the city, so retry it with each of the city's wards.
	inserted, err := n.tryWardInsertion(ctx, query, normalizedAddr, form, results)
	if err != nil {
		return nil, err
	}
	if inserted != nil {
		return inserted, nil
	}
	return results, nil
}

// matchNormalized runs the matching pipeline over an address already processed
// by normalize.NormalizeBasicNormalized.
func (n *Impl) matchNormalized(ctx context.Context, query model.MatchQuery, normalizedAddr string, form addressForm, skipLevenshtein bool) ([]model.MatchedResult, error) {
	pref, searchAddr, basicResults, err := n.detectBasicResultsWithBasic(ctx, normalizedAddr, query.Pref, query.Category)
	if err != nil {
		return nil, fmt.Errorf("detect basic results: %w", err)
	}

	lgCode, machiazaID := extractIDs(basicResults)

	// An address naming no prefecture and no city has nothing to match against,
	// so give up before the pipeline. A misspelled city name still names a city
	// and goes on to the fuzzy search, which scopes itself on that name.
	if pref == model.All && lgCode == "" && machiazaID == "" && n.cityBoundary.Find(searchAddr) <= 0 {
		return []model.MatchedResult{unmatched.CreateUnmatchedResult(normalizedAddr)}, nil
	}

	newContext := func(skipLevenshtein bool) *normalizeContext {
		return &normalizeContext{
			Input: normalizeInput{
				NormalizedAddr: normalizedAddr,
				SearchAddr:     parseSearchAddr(searchAddr),
				Pref:           pref,
				QueryPref:      query.Pref,
				Limit:          query.Limit,
				Category:       query.Category,
				Form:           form,
			},
			State: normalizeState{
				LgCode:          lgCode,
				MachiazaID:      machiazaID,
				BasicResults:    basicResults,
				SkipLevenshtein: skipLevenshtein,
			},
		}
	}

	results, err := n.normalizeByCategory(ctx, newContext(skipLevenshtein), query.Category)
	if err != nil || len(basicResults) > 0 || skipLevenshtein {
		return results, err
	}

	// A Kyoto address writes streets before the town (七本松通中立売上る一観音町).
	// When ABR records no such pair of streets and town,
	// the fuzzy search may answer another town that ABR records under those streets.
	// The address names a town ABR has, so the answer of the fuzzy search is not taken,
	// and the address is matched without the fuzzy search.
	town, err := n.writtenKyotoTown(ctx, searchAddr, pref, normalizedAddr, query.Category)
	if err != nil {
		return nil, fmt.Errorf("town without kyoto streets: %w", err)
	}
	if town == nil || !namesAnotherTown(results, town) {
		return results, nil
	}
	return n.normalizeByCategory(ctx, newContext(true), query.Category)
}

func derefString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// extractIDs extracts lgCode and machiazaID from basic results.
func extractIDs(basicResults []model.MatchedResult) (string, string) {
	if len(basicResults) == 0 {
		return "", ""
	}
	ids := basicResults[0].IDs
	return derefString(ids.LgCode), derefString(ids.MachiazaID)
}

// normalizeByCategory processes normalization based on category type.
func (n *Impl) normalizeByCategory(ctx context.Context, nctx *normalizeContext, category model.Category) ([]model.MatchedResult, error) {
	if category == "" {
		category = model.CategoryAll
	}

	switch category {
	case model.CategoryBasic:
		return n.normalizeBasic(ctx, nctx)
	case model.CategoryResidential:
		if !n.hasResidential {
			return nil, fmt.Errorf("residential %w", ErrDataUnavailable)
		}
		return n.tryTwoStageOrFallback(ctx, nctx, n.tryTwoStageResidential)
	case model.CategoryParcel:
		if !n.hasParcel {
			return nil, fmt.Errorf("parcel %w", ErrDataUnavailable)
		}
		return n.tryTwoStageOrFallback(ctx, nctx, n.tryTwoStageParcel)
	case model.CategoryAll:
		if !n.hasResidential {
			return nil, fmt.Errorf("residential %w", ErrDataUnavailable)
		}
		if !n.hasParcel {
			return nil, fmt.Errorf("parcel %w", ErrDataUnavailable)
		}
		return n.normalizeAll(ctx, nctx)
	default:
		return nil, fmt.Errorf("%w: %s", ErrUnknownCategory, category)
	}
}

// tryTwoStageOrFallback tries the given two-stage function and falls back if no results.
func (n *Impl) tryTwoStageOrFallback(ctx context.Context, nctx *normalizeContext, tryFunc func(context.Context, *normalizeContext) ([]model.MatchedResult, error)) ([]model.MatchedResult, error) {
	results, err := tryFunc(ctx, nctx)
	if err != nil {
		return nil, err
	}
	if results != nil {
		return results, nil
	}
	return n.handleFallback(ctx, nctx)
}
