package matching

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"unicode/utf8"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/matching/levenshtein"
	"github.com/digital-go-jp/abr-geocoder/abrg/internal/matching/unmatched"
	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
	"github.com/digital-go-jp/abr-geocoder/abrg/internal/transform"
)

// debugMatchPath records which non-exact resolution path produced the result,
// so unexpected resolutions can be traced in production with LOG_LEVEL=DEBUG.
// Each request fires at most a handful of these, never per-character work;
// the early level check keeps the disabled cost to the variadic call itself.
func debugMatchPath(ctx context.Context, path, address string, attrs ...any) {
	if !slog.Default().Enabled(ctx, slog.LevelDebug) {
		return
	}
	slog.DebugContext(ctx, "match resolved by fallback path",
		append([]any{"event", "match_path", "path", path, "address", address}, attrs...)...)
}

// handleFallback resolves an address that produced no basic results by trying
// progressively coarser sources: a city record, a Levenshtein city match, then
// the prefecture record. Each stage returns nil results when it does not apply.
func (n *Impl) handleFallback(ctx context.Context, nctx *normalizeContext) ([]model.MatchedResult, error) {
	if len(nctx.State.BasicResults) > 0 {
		return n.handleBasicFallback(ctx, nctx)
	}

	results, err := n.tryCityRecordSearch(ctx, nctx)
	if err != nil || results != nil {
		return results, err
	}

	results, err = n.tryLevenshteinCitySearch(ctx, nctx)
	if err != nil || results != nil {
		return results, err
	}

	results, err = n.tryPrefectureRecordSearch(ctx, nctx)
	if err != nil || results != nil {
		return results, err
	}

	// Last resort: return completely unmatched
	debugMatchPath(ctx, "unmatched", nctx.Input.NormalizedAddr)
	return []model.MatchedResult{unmatched.CreateUnmatchedResult(nctx.Input.NormalizedAddr)}, nil
}

// tryCityRecordSearch looks for a city-level match in cache_city before
// Levenshtein. This handles city-only addresses (e.g., "鎌ガ谷市", "柴田郡大河原町").
func (n *Impl) tryCityRecordSearch(ctx context.Context, nctx *normalizeContext) ([]model.MatchedResult, error) {
	searchAddrStr := nctx.Input.SearchAddr.String()
	fuzzy := false
	cityResult, err := n.queryCityRecord(ctx, searchAddrStr, nctx.Input.Pref, nctx.Input.NormalizedAddr)
	if err != nil {
		return nil, fmt.Errorf("city record query: %w", err)
	}
	if cityResult == nil {
		// Fuzzy city match for addresses with mask/unknown characters (e.g., "●橋市")
		cityResult, err = n.queryCityRecordFuzzy(ctx, searchAddrStr, nctx.Input.Pref, nctx.Input.NormalizedAddr)
		if err != nil {
			return nil, fmt.Errorf("fuzzy city record query: %w", err)
		}
		fuzzy = true
	}
	if cityResult == nil {
		return nil, nil
	}
	if fuzzy {
		results, err := n.searchTownUnderCity(ctx, nctx, cityResult)
		if err != nil || results != nil {
			return results, err
		}
		if n.cityNameTooShortForFuzzy(searchAddrStr) {
			return nil, nil
		}
	}

	debugMatchPath(ctx, "city_fallback", nctx.Input.NormalizedAddr, "fuzzy", fuzzy)
	return []model.MatchedResult{*cityResult}, nil
}

// minFuzzyCityRunes is the shortest city name that a fuzzy match alone may correct.
const minFuzzyCityRunes = 3

// cityNameTooShortForFuzzy reports whether the city name of searchAddr is too short
// to be corrected to a nearby name without a town that confirms the correction.
// One differing character changes half of a two-character name.
// 東京都 has no 中区, and 港区 is one character away from it.
func (n *Impl) cityNameTooShortForFuzzy(searchAddr string) bool {
	cityEnd := n.cityBoundary.Find(searchAddr)
	return cityEnd > 0 && utf8.RuneCountInString(searchAddr[:cityEnd]) < minFuzzyCityRunes
}

// searchTownUnderCity looks the town up again under the city the address's
// misspelled city name was corrected to (鷹栖村10線3号 under 鷹栖町).
// The town must match exactly, and the results are scored by how far the
// corrected address is from the input.
// It returns nil when no town matches.
func (n *Impl) searchTownUnderCity(ctx context.Context, nctx *normalizeContext, city *model.MatchedResult) ([]model.MatchedResult, error) {
	searchAddr := nctx.Input.SearchAddr.String()
	cityEnd := n.cityBoundary.Find(searchAddr)
	if cityEnd <= 0 || cityEnd == len(searchAddr) {
		return nil, nil
	}
	sa := city.StructuredAddress
	cityName, _ := transform.TextForDB(derefString(sa.County) + derefString(sa.City) + derefString(sa.Ward))
	corrected := cityName + searchAddr[cityEnd:]

	results, _, err := detectMachiaza(ctx, n.repo, corrected, nctx.Input.Pref, nctx.Input.NormalizedAddr, lotQuery{category: nctx.Input.Category})
	if err != nil {
		return nil, fmt.Errorf("town search under corrected city: %w", err)
	}
	if len(results) == 0 || results[0].StructuredAddress.OazaCho == nil {
		return nil, nil
	}

	score := levenshtein.Score(searchAddr, corrected)
	for i := range results {
		results[i].Score = min(results[i].Score, score)
	}
	setUnmatchedAddress(&results[0], nctx.Input.NormalizedAddr, corrected)
	debugMatchPath(ctx, "town_under_corrected_city", nctx.Input.NormalizedAddr, "score", score)
	return results, nil
}

// tryLevenshteinCitySearch finds a city-level match for cases like
// "神田鍛冶町二丁目" where the specific chome does not exist. Skipped when
// tryLevenshteinFallback already searched (avoids a duplicate search in CategoryAll).
func (n *Impl) tryLevenshteinCitySearch(ctx context.Context, nctx *normalizeContext) ([]model.MatchedResult, error) {
	if nctx.State.SkipLevenshtein {
		return nil, nil
	}

	levenResults, err := levenshtein.Search(ctx, n.repo, n.buildLevenshteinParams(nctx, nctx.State.LgCode, nctx.State.MachiazaID))
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("levenshtein search: %w", err)
	}
	if len(levenResults) == 0 {
		return nil, nil
	}

	debugMatchPath(ctx, "levenshtein_city", nctx.Input.NormalizedAddr,
		"results", len(levenResults), "score", levenResults[0].Score)
	return levenResults, nil
}

// tryPrefectureRecordSearch falls back to the prefecture record when the
// prefecture is known but nothing more specific matched.
func (n *Impl) tryPrefectureRecordSearch(ctx context.Context, nctx *normalizeContext) ([]model.MatchedResult, error) {
	if nctx.Input.Pref == "" || nctx.Input.Pref == model.All {
		return nil, nil
	}

	prefResult, err := n.queryPrefectureRecord(ctx, nctx.Input.Pref, nctx.Input.NormalizedAddr)
	if err != nil {
		return nil, fmt.Errorf("prefecture record query: %w", err)
	}
	if prefResult == nil {
		return nil, nil
	}

	debugMatchPath(ctx, "prefecture_fallback", nctx.Input.NormalizedAddr)
	return []model.MatchedResult{*prefResult}, nil
}

// handleBasicFallback tries to find more specific matches (chome or oaza_cho) when applicable.
func (n *Impl) handleBasicFallback(ctx context.Context, nctx *normalizeContext) ([]model.MatchedResult, error) {
	basic := &nctx.State.BasicResults[0]

	// When chome is not yet matched, try to find a more specific record
	if basic.StructuredAddress.Chome == nil {
		if basic.Machiaza.HasChome {
			// has_chome=true but no chome in result - try to find chome-specific record
			results, err := n.tryChomeSearch(ctx, nctx)
			if err != nil {
				return nil, err
			}
			if results != nil {
				return results, nil
			}
		} else if basic.StructuredAddress.OazaCho == nil {
			// City-level match only - try to find oaza_cho with chome pattern
			results, err := n.tryOazaChoSearch(ctx, nctx)
			if err != nil {
				return nil, err
			}
			if results != nil {
				return results, nil
			}
		}
	}

	// Numeric-only koaza (e.g., 七尾市大田町111): the number was split off as a
	// chome/parcel candidate, but those interpretations have all failed by this
	// point, so try it as part of the machiaza name. (issue #259)
	if basic.StructuredAddress.Chome == nil && basic.StructuredAddress.Koaza == nil {
		results, err := n.tryNumericKoazaSearch(ctx, nctx)
		if err != nil {
			return nil, err
		}
		if results != nil {
			return results, nil
		}
	}

	// Set unmatched address if not already computed
	// Skip if Levenshtein fallback was used (UnmatchedAddress already computed correctly)
	// Pass original searchAddr so extractUnmatchedWithColonNoAt can detect chome patterns
	// (e.g., "1-1" → detects "1丁目" in matchedAddr → returns "-1")
	if basic.UnmatchedAddress == nil && !nctx.State.UsedLevenshtein {
		setUnmatchedAddress(basic, nctx.Input.NormalizedAddr, nctx.Input.SearchAddr.String())
	}
	return nctx.State.BasicResults, nil
}

// tryChomeSearch tries to find a chome-specific record when has_chome=true but no chome in result.
func (n *Impl) tryChomeSearch(ctx context.Context, nctx *normalizeContext) ([]model.MatchedResult, error) {
	chomeSearchAddr, ok := convertedToChome(nctx.Input.SearchAddr)
	if !ok {
		return nil, nil
	}

	results, _, err := detectMachiaza(ctx, n.repo, chomeSearchAddr.String(), nctx.Input.Pref, nctx.Input.NormalizedAddr, lotQuery{category: nctx.Input.Category})
	if err != nil {
		return nil, fmt.Errorf("chome search: %w", err)
	}
	if len(results) == 0 || results[0].StructuredAddress.Chome == nil {
		return nil, nil
	}

	debugMatchPath(ctx, "chome_correction", nctx.Input.NormalizedAddr)
	setUnmatchedAddress(&results[0], nctx.Input.NormalizedAddr, nctx.Input.SearchAddr.String())
	return results, nil
}

// tryNumericKoazaSearch interprets the first number part as a numeric-only koaza
// (e.g., "7尾市大田町:111" → normalized_address "7尾市大田町111"). Numeric koaza
// records are stored without the chome marker "@", so neither the base search nor
// the chome fallback can reach them. Remaining numbers are resolved as a parcel
// under the koaza's machiaza (e.g., 大田町111-11 → 地番11).
func (n *Impl) tryNumericKoazaSearch(ctx context.Context, nctx *normalizeContext) ([]model.MatchedResult, error) {
	sa := nctx.Input.SearchAddr
	if sa.HasChome || sa.LeadingHyphen || sa.Base == "" || len(sa.Numbers) == 0 {
		return nil, nil
	}

	results, err := queryAddressResults(ctx, n.repo, sa.Base+sa.Numbers[0], nctx.Input.Pref, nctx.Input.NormalizedAddr, lotQuery{})
	if err != nil {
		return nil, fmt.Errorf("numeric koaza search: %w", err)
	}
	if len(results) == 0 || results[0].StructuredAddress.Koaza == nil {
		return nil, nil
	}
	koaza := &results[0]

	// Consume the first number into the base; the building name is deliberately
	// excluded from the search string because setTwoStageUnmatchedAddress recovers
	// it from the normalized address (including it here would duplicate the entry).
	base := sa.Base + sa.Numbers[0]
	rest := sa.Numbers[1:]

	// Parcel resolution of the remaining numbers only when the requested category
	// includes parcel data (empty means CategoryAll, see normalizeByCategory).
	parcelAllowed := nctx.Input.Category == model.CategoryParcel ||
		nctx.Input.Category == model.CategoryAll || nctx.Input.Category == ""

	if parcelAllowed && len(rest) > 0 {
		parcelAddr := parsedAddress{Base: base, Numbers: rest}
		parcelResults, err := n.twoStageSearch.normalizeWithBasic(ctx, model.CategoryParcel, results, parcelAddr)
		if err != nil {
			return nil, err
		}
		if len(parcelResults) > 0 {
			debugMatchPath(ctx, "numeric_koaza", nctx.Input.NormalizedAddr, "parcel", true)
			setTwoStageUnmatchedAddress(&parcelResults[0], nctx.Input.NormalizedAddr, parcelAddr)
			return parcelResults, nil
		}
	}

	// Numbers not resolved as a parcel stay unmatched (e.g. rsdtdsp category: "-11").
	if len(rest) > 0 {
		koaza.UnmatchedAddress = append(koaza.UnmatchedAddress, "-"+strings.Join(rest, "-"))
	}
	debugMatchPath(ctx, "numeric_koaza", nctx.Input.NormalizedAddr, "parcel", false)
	// The koaza consumed the numbers, so only the building name and any extra
	// tokens the normalized address carries are still unmatched.
	setTwoStageUnmatchedAddress(koaza, nctx.Input.NormalizedAddr, parsedAddress{Base: base})
	return results, nil
}

// tryOazaChoSearch tries to find an oaza_cho record for city-level matches.
func (n *Impl) tryOazaChoSearch(ctx context.Context, nctx *normalizeContext) ([]model.MatchedResult, error) {
	chomeSearchAddr, ok := convertedToChome(nctx.Input.SearchAddr)
	if !ok {
		return nil, nil
	}

	cityBasedSearchAddr := buildCityBasedSearchAddr(nctx.State.BasicResults[0].StructuredAddress, chomeSearchAddr.String())
	results, _, err := detectMachiaza(ctx, n.repo, cityBasedSearchAddr, nctx.Input.Pref, nctx.Input.NormalizedAddr, lotQuery{category: nctx.Input.Category})
	if err != nil {
		return nil, fmt.Errorf("oaza_cho search: %w", err)
	}
	if len(results) == 0 || results[0].StructuredAddress.OazaCho == nil {
		return nil, nil
	}

	debugMatchPath(ctx, "oaza_cho_correction", nctx.Input.NormalizedAddr)
	adjustedSearchAddr := adjustSearchAddrForMatch(nctx.Input.SearchAddr, results[0].StructuredAddress.OazaCho)
	setUnmatchedAddress(&results[0], nctx.Input.NormalizedAddr, adjustedSearchAddr)
	return results, nil
}
