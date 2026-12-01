package matching

import (
	"context"
	"strings"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
)

// tryTwoStageResidential attempts residential normalization using TwoStageSearch.
// Returns results with unmatched_address set, or nil if not found.
func (n *Impl) tryTwoStageResidential(ctx context.Context, nctx *normalizeContext) ([]model.MatchedResult, error) {
	if len(nctx.State.BasicResults) == 0 {
		return nil, nil
	}

	basic := &nctx.State.BasicResults[0]
	plain := nctx.Input.SearchAddr

	// A town with chome rows may write the chome as the first number ("舞浜2-11").
	var converted parsedAddress
	chomeConverted := false
	if namesNoChome(basic) {
		converted, chomeConverted = convertedToChome(plain)
	}
	hasResidences := basic.Machiaza.RsdtdspCount > 0

	var candidates []parsedAddress
	switch {
	case !chomeConverted && !hasResidences:
		return nil, nil
	case !chomeConverted:
		candidates = []parsedAddress{plain}
	case hasResidences && writesBlockAndNumber(&nctx.Input):
		// The matched row holds residences of its own
		// and the address writes 番 and 号,
		// so the first number is a block.
		// "湊新田2番9号" is block 2 of 湊新田, not block 9 of 湊新田二丁目.
		candidates = []parsedAddress{plain, converted}
	default:
		// The matched row may hold no residence while its chome rows do.
		// 舞浜 (lg_code=122271 machiaza_id=0018000) holds none,
		// and 舞浜２丁目 (lg_code=122271 machiaza_id=0018002) holds some.
		candidates = []parsedAddress{converted}
	}

	for _, searchAddr := range candidates {
		results, err := n.twoStageSearch.normalizeWithBasic(
			ctx, model.CategoryResidential, nctx.State.BasicResults, searchAddr,
		)
		if err != nil {
			return nil, err
		}
		if results != nil {
			return withTwoStageUnmatched(results, nctx.Input.NormalizedAddr, searchAddr), nil
		}
	}
	return nil, nil
}

// namesNoChome reports whether basic matched a town that has chome rows without naming a chome.
// The first number of such an address may be the chome.
func namesNoChome(basic *model.MatchedResult) bool {
	return basic.Machiaza.HasChome && basic.StructuredAddress.Chome == nil
}

// writesBlockAndNumber reports whether the address writes its numbers as a block and a residence number ("2番9号").
// An address with more numbers may carry a chome in front of the block, so it does not count.
func writesBlockAndNumber(input *normalizeInput) bool {
	return input.AddressType == model.NormalizeCategoryResidential && len(input.SearchAddr.Numbers) <= 2
}

// tryTwoStageParcel attempts parcel normalization using TwoStageSearch.
// Returns results with unmatched_address set, or nil if not found.
func (n *Impl) tryTwoStageParcel(ctx context.Context, nctx *normalizeContext) ([]model.MatchedResult, error) {
	if len(nctx.State.BasicResults) == 0 {
		return nil, nil
	}

	basic := &nctx.State.BasicResults[0]

	searchAddr := nctx.Input.SearchAddr.String()
	if basic.StructuredAddress.KyotoSt != nil {
		afterColon := strings.Join(nctx.Input.SearchAddr.Numbers, "-")
		searchAddr = buildSearchAddrWithoutKyotoSt(&basic.StructuredAddress, afterColon)
	}

	// For has_chome addresses without existing chome notation:
	// First try with chome adjustment (handles "南2条西1-5-2F" -> chome=1, parcel=5)
	// Then fall back to no adjustment (handles "舞浜2-11" -> parcel=2-11)
	// No chome follows a koaza (字四ッ屋80-9), so a koaza match is not adjusted.
	// A match that names its chome (菅原通１丁 in 菅原通1丁10番地3) is not adjusted either.
	parsedSearchAddr := parseSearchAddr(searchAddr)
	if namesNoChome(basic) && !parsedSearchAddr.HasChome && basic.StructuredAddress.Koaza == nil {
		adjusted := convertColonToChome(parsedSearchAddr)
		adjustedSearchAddr := adjusted.String()
		if adjustedSearchAddr != searchAddr {
			results, err := n.twoStageSearch.normalizeWithBasic(
				ctx, model.CategoryParcel, nctx.State.BasicResults, adjusted,
			)
			if err != nil {
				return nil, err
			}
			if results != nil {
				return withTwoStageUnmatched(results, nctx.Input.NormalizedAddr, adjusted), nil
			}
		}
	}

	results, err := n.twoStageSearch.normalizeWithBasic(
		ctx, model.CategoryParcel, nctx.State.BasicResults, parsedSearchAddr,
	)
	if err != nil {
		return nil, err
	}
	if results != nil {
		return withTwoStageUnmatched(results, nctx.Input.NormalizedAddr, parsedSearchAddr), nil
	}

	return nil, nil
}

// withTwoStageUnmatched sets the unmatched address of each two-stage result
// from the search address it was found with, and returns the results.
func withTwoStageUnmatched(results []model.MatchedResult, normalizedAddr string, used parsedAddress) []model.MatchedResult {
	for i := range results {
		setTwoStageUnmatchedAddress(&results[i], normalizedAddr, used)
	}
	return results
}
