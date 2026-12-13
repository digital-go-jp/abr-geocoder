// Package levenshtein provides fuzzy address matching using Levenshtein distance.
// This file contains result processing and selection functions.
package levenshtein

import (
	"cmp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/char"
	"github.com/digital-go-jp/abr-geocoder/abrg/internal/matchlevel"
	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
	"github.com/digital-go-jp/abr-geocoder/abrg/internal/repository"
	"github.com/digital-go-jp/abr-geocoder/abrg/internal/util"
)

// Match priority scores for selectBySearchNumbers (higher is better).
const (
	// matchScoreOazaCho is the score when searchNumbers matches oaza_cho.
	matchScoreOazaCho = 1
	// matchScoreKoazaContains is the score when koaza contains searchNumbers.
	matchScoreKoazaContains = 2
	// matchScoreKoazaPrefix is the score when koaza starts with searchNumbers (best match).
	matchScoreKoazaPrefix = 3
)

// ExtractSearchNumbers extracts the number portion from a search address.
//
//	e.g., "港区虎ノ門:1-23-1" -> "1-23-1"
func ExtractSearchNumbers(searchAddr string) string {
	// If colon exists, everything after it is the number portion
	if _, after, found := strings.Cut(searchAddr, ":"); found {
		return after
	}

	if searchAddr == "" {
		return ""
	}

	// No colon found - try to extract trailing number pattern
	// First, strip common suffixes like "号" that may follow numbers
	addr := strings.TrimSuffix(searchAddr, "号")
	return util.ExtractTrailingAddressNumbers(addr)
}

// processResults processes query results and returns normalized results.
// It also returns the first candidate skipped for reading the lot number as
// its chome, or nil if none was.
func processResults(candidates []repository.BasicResult, searchAddr, searchNumbers, normalizedAddr string, limit int) (results []model.MatchedResult, numberChome *repository.BasicResult) {
	town := townBeforeParcelPrefix(searchAddr, searchNumbers)
	townIDs := map[string]bool{}
	searchRunes := []rune(searchAddr)
	var scoredResults []scored

	for i := range candidates {
		brd := &candidates[i]
		stdAddress := brd.NormalizedAddress
		if town != "" && stdAddress == town {
			townIDs[brd.LgCode+brd.MachiazaID] = true
		}

		// Skip candidates with chome mismatch
		if hasChomeMismatch(searchAddr, brd.Chome) {
			continue
		}

		// Skip a chome made from a lot number when no chome is written
		// (e.g., "鹿島田:1004" vs 鹿島田1丁目), which would leave the number unmatched.
		// The town is then the one written, so a town ranked after it is another
		// town that only looks alike.
		if takesNumberAsChome(searchAddr, searchNumbers, brd.Chome) {
			if numberChome == nil {
				numberChome = brd
			}
			continue
		}
		if numberChome != nil && !sameOaza(brd, numberChome) {
			continue
		}

		if shouldSkipChomeResult(searchAddr, searchNumbers, stdAddress) {
			continue
		}

		// Skip partial koaza matches where searchAddr ends with digits that match
		// only the digit prefix of a koaza (e.g., "大聖寺上木町95" vs koaza "95の").
		// The trailing digits are likely a parcel/house number, not a koaza reference.
		if isPartialKoazaMatch(searchAddr, stdAddress) {
			continue
		}

		// Skip false chome matches from kanji numeral conversion in place names.
		// e.g., "久保田一ノ山1523" → KanjiToArabic → "久保田1ノ山:1523"
		// falsely matches "久保田1@" (久保田1丁目) because the "1" came from 一 in 一ノ山.
		if isFalseChomeMatch(searchAddr, stdAddress) {
			continue
		}

		scoredResults = append(scoredResults, scored{toMatchedResult(brd, searchAddr, searchRunes, searchNumbers, normalizedAddr), stdAddress})
	}

	results = sortByScore(scoredResults, searchRunes)

	// A town written exactly, followed by a parcel number with a prefix
	// (三島ヰ6697), outranks other towns that read the prefix as part of their
	// name (三島ヰ is as near 三島細谷 as 三島).
	if len(townIDs) > 0 {
		results = preferTown(results, townIDs, normalizedAddr)
	} else {
		// Select best variant among results with the same top score
		results = selectBestFromTiedResults(results, searchNumbers, normalizedAddr)
	}

	if len(results) > limit {
		results = results[:limit]
	}

	return results, numberChome
}

// scored is a result and the normalized address it was scored against.
type scored struct {
	result model.MatchedResult
	addr   string
}

// sortByScore returns the results of s by score, highest first.
// The score reads a small kana as its full-size form,
// so two towns whose names differ only in the size of a kana score the same.
// Of such a pair the town written in the sizes of the search address comes first.
func sortByScore(s []scored, searchRunes []rune) []model.MatchedResult {
	slices.SortFunc(s, func(a, b scored) int {
		return cmp.Compare(b.result.Score, a.result.Score)
	})
	searchHasSmall := util.HasSmallKana(string(searchRunes))
	for i := range s {
		if !searchHasSmall && !util.HasSmallKana(s[i].addr) {
			continue
		}
		// A swap brings in an address with the same full-size form, so folded stays valid.
		folded := util.WithFullSizeKana(s[i].addr)
		for j := i + 1; j < len(s) && s[j].result.Score == s[i].result.Score; j++ {
			if s[i].addr != s[j].addr && folded == util.WithFullSizeKana(s[j].addr) &&
				runeDistance(searchRunes, s[j].addr, false) < runeDistance(searchRunes, s[i].addr, false) {
				s[i], s[j] = s[j], s[i]
			}
		}
	}
	var results []model.MatchedResult
	for i := range s {
		results = append(results, s[i].result)
	}
	return results
}

// toMatchedResult scores a candidate against the search address and builds its
// result. searchRunes is searchAddr decoded into runes.
func toMatchedResult(brd *repository.BasicResult, searchAddr string, searchRunes []rune, searchNumbers, normalizedAddr string) model.MatchedResult {
	result := repository.BasicResultToPartialNormalized(brd)

	// The query filters candidates by util.EditDistance, which weighs a kanji or kana as 3.
	// The score is the distance in characters.
	result.Score = scoreRunes(searchRunes, brd.NormalizedAddress)
	if result.Score >= 1 && searchAddr != brd.NormalizedAddress {
		// The two differ in the size of a kana, which the distance does not count.
		result.Score = maxFuzzyMatchScore
	}
	result.MatchLevel = matchlevel.DetermineMatchLevel(&result.IDs)
	result.MatchedAddress = model.FormatAddress(&result.StructuredAddress)
	result.UnmatchedAddress = extractUnmatchedAddress(searchNumbers, &result.StructuredAddress, searchAddr, normalizedAddr, result.MatchedAddress)
	return result
}

// sameOaza reports whether a and b are in the same oaza of the same city,
// told by the oaza part of the machiaza ID.
func sameOaza(a, b *repository.BasicResult) bool {
	return a.LgCode == b.LgCode && a.MachiazaID[:min(model.MachiazaBaseLength, len(a.MachiazaID))] == b.MachiazaID[:min(model.MachiazaBaseLength, len(b.MachiazaID))]
}

// shouldSkipChomeResult reports whether a chome result (one with @) answers a
// search that names neither a chome nor a number.
func shouldSkipChomeResult(searchAddr, searchNumbers, stdAddress string) bool {
	hasSearchAtSign := strings.Contains(searchAddr, "@")
	hasSearchNumbers := searchNumbers != ""
	hasResultAtSign := strings.Contains(stdAddress, "@")

	return !hasSearchAtSign && !hasSearchNumbers && hasResultAtSign
}

// isPartialKoazaMatch returns true if stdAddress is searchAddr plus a non-digit suffix,
// and searchAddr ends with a digit. This indicates the trailing digits in searchAddr are
// a parcel/house number, not part of the koaza in stdAddress.
//
//	e.g., searchAddr="加賀市大聖寺上木町95", stdAddress="加賀市大聖寺上木町95ノ" -> true
//	e.g., searchAddr="加賀市大聖寺上木町95ノ", stdAddress="加賀市大聖寺上木町95ノ" -> false (exact match)
func isPartialKoazaMatch(searchAddr, stdAddress string) bool {
	if len(stdAddress) <= len(searchAddr) || !strings.HasPrefix(stdAddress, searchAddr) {
		return false
	}
	// searchAddr must end with a digit
	if len(searchAddr) == 0 || !char.IsASCIIDigit(searchAddr[len(searchAddr)-1]) {
		return false
	}
	// The extra suffix in stdAddress must be non-digit
	suffix := stdAddress[len(searchAddr):]
	for i := 0; i < len(suffix); i++ {
		if char.IsASCIIDigit(suffix[i]) {
			return false
		}
	}
	return true
}

// selectBestFromTiedResults selects the best result when multiple results have the same top score.
func selectBestFromTiedResults(results []model.MatchedResult, searchNumbers, originalAddr string) []model.MatchedResult {
	if len(results) <= 1 {
		return results
	}

	topScore := results[0].Score
	sameScoreResults := collectSameScoreResults(results, topScore)

	if len(sameScoreResults) <= 1 {
		return results
	}

	// First try: select by searchNumbers matching koaza
	// (e.g., searchNumbers "4" prefers koaza "4号" over "1号")
	if searchNumbers != "" {
		if selected := selectBySearchNumbers(sameScoreResults, searchNumbers); selected != nil {
			return append([]model.MatchedResult{*selected}, results[len(sameScoreResults):]...)
		}
	} else if originalAddr != "" {
		// Fallback: use jaccard similarity with originalAddr
		// This handles cases where multiple records have same normalized_address but different oaza_cho/koaza
		// (e.g., "大一本松" vs "大1本松", "八の坪" vs "8の坪")
		selected := SelectBestByJaccard(sameScoreResults, originalAddr)
		return append(selected, results[len(sameScoreResults):]...)
	}

	return results
}

func collectSameScoreResults(results []model.MatchedResult, topScore float64) []model.MatchedResult {
	n := 1
	for n < len(results) && results[n].Score == topScore {
		n++
	}
	return results[:n]
}

// selectBySearchNumbers selects the result whose oaza_cho or koaza best matches searchNumbers.
func selectBySearchNumbers(results []model.MatchedResult, searchNumbers string) *model.MatchedResult {
	if searchNumbers == "" || len(results) == 0 {
		return nil
	}

	var best *model.MatchedResult
	bestScore := -1

	for i := range results {
		score := 0

		// Check oaza_cho (e.g., "北11条西" for searchNumbers "11")
		if oaza := results[i].StructuredAddress.OazaCho; oaza != nil {
			if strings.Contains(*oaza, searchNumbers) {
				score = matchScoreOazaCho
			}
		}

		// Check koaza (e.g., "4号" for searchNumbers "4")
		if koaza := results[i].StructuredAddress.Koaza; koaza != nil {
			if strings.Contains(*koaza, searchNumbers) {
				// Prefer exact prefix match
				if strings.HasPrefix(*koaza, searchNumbers) {
					score = matchScoreKoazaPrefix
				} else if score < matchScoreKoazaContains {
					score = matchScoreKoazaContains
				}
			}
		}

		if score > bestScore {
			bestScore = score
			best = &results[i]
		}
	}

	return best
}

// isFalseChomeMatch returns true if stdAddress has a chome marker (@) but
// searchAddr's base part extends beyond the oaza with non-digit characters,
// indicating a sub-locality place name (e.g., 一ノ山) that contains a digit
// from kanji numeral conversion.
//
//	e.g., searchAddr="久保田1ノ山:1523", stdAddress="久保田1@" → true (一ノ山 is a place name)
//	e.g., searchAddr="久保田1:23",       stdAddress="久保田1@" → false (1 is a real chome number)
func isFalseChomeMatch(searchAddr, stdAddress string) bool {
	if !strings.Contains(stdAddress, "@") || strings.Contains(searchAddr, "@") {
		return false
	}

	// Extract oaza part from stdAddress: everything before digit+@
	atIdx := strings.Index(stdAddress, "@")
	if atIdx <= 0 {
		return false
	}
	oazaEnd := atIdx
	for oazaEnd > 0 && char.IsASCIIDigit(stdAddress[oazaEnd-1]) {
		oazaEnd--
	}
	if oazaEnd == atIdx {
		return false // No digit before @
	}
	oaza := stdAddress[:oazaEnd]

	// Extract base of searchAddr (before colon)
	searchBase, _, _ := strings.Cut(searchAddr, ":")

	// Check if searchAddr base extends beyond the oaza
	if !strings.HasPrefix(searchBase, oaza) {
		return false
	}
	extra := searchBase[len(oaza):]
	if extra == "" {
		return false // Exact match, no extra chars
	}

	// If extra contains only digits, it could be a real chome number
	for i := range len(extra) {
		if !char.IsASCIIDigit(extra[i]) {
			return true // Non-digit in extra → place name, not chome
		}
	}
	return false
}

// townBeforeParcelPrefix returns the town in searchAddr when the town is
// followed by a parcel-number prefix and the number section, as 3島 is in
// "3島ヰ:6697" and 柳田町ヒ in "柳田町ヒヱ145-1".
// It returns "" when no prefix sits before the numbers.
func townBeforeParcelPrefix(searchAddr, searchNumbers string) string {
	if searchNumbers == "" {
		return ""
	}
	base, _, hasColon := strings.Cut(searchAddr, ":")
	if !hasColon {
		var ok bool
		if base, ok = strings.CutSuffix(searchAddr, searchNumbers); !ok {
			return ""
		}
	}
	last, size := utf8.DecodeLastRuneInString(base)
	if size == 0 || size == len(base) || !util.IsParcelNumberPrefix(last) {
		return ""
	}
	return base[:len(base)-size]
}

// preferTown returns results with the town named by townIDs, each an
// lg_code and machiaza_id joined, in front with the top score.
// Among several towns of that name, the one written closest to originalAddr
// is taken.
func preferTown(results []model.MatchedResult, townIDs map[string]bool, originalAddr string) []model.MatchedResult {
	var towns, others []model.MatchedResult
	for _, r := range results {
		if lg, mid := r.IDs.LgCode, r.IDs.MachiazaID; lg != nil && mid != nil && townIDs[*lg+*mid] {
			towns = append(towns, r)
		} else {
			others = append(others, r)
		}
	}
	if len(towns) == 0 {
		return results
	}
	best := SelectBestByJaccard(towns, originalAddr)[0]
	best.Score = max(best.Score, results[0].Score)
	return append([]model.MatchedResult{best}, others...)
}
