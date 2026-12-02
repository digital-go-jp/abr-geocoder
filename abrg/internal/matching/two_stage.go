package matching

import (
	"context"
	"strings"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
)

// residentialCandidate is a reading of the search address to try against the residences.
type residentialCandidate struct {
	searchAddr parsedAddress
	// needsNumber accepts the reading only when the residence number is found too.
	needsNumber bool
}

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

	var candidates []residentialCandidate
	switch {
	case !chomeConverted && !hasResidences:
		return nil, nil
	case !chomeConverted:
		candidates = []residentialCandidate{{searchAddr: plain}}
	case hasResidences && writesBlockAndNumber(&nctx.Input):
		// The matched row holds residences of its own
		// and the address writes 番 and 号,
		// so the first number is a block.
		// "湊新田2番9号" is block 2 of 湊新田, not block 9 of 湊新田二丁目.
		candidates = []residentialCandidate{{searchAddr: plain}, {searchAddr: converted}}
	case hasResidences:
		// Written with hyphens, the first number is read as the chome first.
		// When no chome row holds the residence, it is a block of the matched row.
		// "井深町1-1" is block 1 of 井深町, whose chome rows hold no residence.
		// That reading stands only when the residence number is found too.
		// A block alone would take "湊新田1" away from 湊新田一丁目.
		candidates = []residentialCandidate{{searchAddr: converted}, {searchAddr: plain, needsNumber: true}}
	default:
		// The matched row holds no residence while its chome rows may.
		// 舞浜 (lg_code=122271 machiaza_id=0018000) holds none,
		// and 舞浜２丁目 (lg_code=122271 machiaza_id=0018002) holds some.
		candidates = []residentialCandidate{{searchAddr: converted}}
	}

	for _, c := range candidates {
		results, err := n.twoStageSearch.normalizeWithBasic(
			ctx, model.CategoryResidential, nctx.State.BasicResults, c.searchAddr,
		)
		if err != nil {
			return nil, err
		}
		if len(results) == 0 || c.needsNumber && results[0].MatchLevel != model.MatchLevelResidentialDetail {
			continue
		}
		return withTwoStageUnmatched(results, nctx.Input.NormalizedAddr, c.searchAddr), nil
	}
	return nil, nil
}

// namesNoChome reports whether basic matched a town that has chome rows without naming a chome.
// The first number of such an address may be the chome.
// No chome follows a koaza (字四ッ屋80-9), so a koaza match does not count.
func namesNoChome(basic *model.MatchedResult) bool {
	sa := &basic.StructuredAddress
	return basic.Machiaza.HasChome && sa.Chome == nil && sa.Koaza == nil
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
	// A match that names its chome (菅原通１丁 in 菅原通1丁10番地3) is not adjusted either.
	parsedSearchAddr := parseSearchAddr(searchAddr)
	if namesNoChome(basic) && !parsedSearchAddr.HasChome {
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
