package matching

import (
	"regexp"
	"strings"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
	"github.com/digital-go-jp/abr-geocoder/abrg/internal/transform"
	"github.com/digital-go-jp/abr-geocoder/abrg/internal/util"
)

// maxTownTypos is the number of single-character substitutions tolerated in a
// town name for the two-stage (residential/parcel) search to still run after a
// Levenshtein fallback.
const maxTownTypos = 1

// fuzzyMatchAllowsTwoStage reports whether the Levenshtein-matched town lets the
// residential/parcel search resolve the number section. parcelPrefix is set when
// the town is short of the input by exactly that parcel-number prefix, which
// implies allowed.
//
// A same-length substitution leaves the number section where an exact match
// would put it, so the digits cannot be misread. Insertions, deletions, or a
// digit absorbed into the town name (e.g. 福室字久保野2-5 → 福室字久保野二番)
// change the town's rune length and are rejected, keeping the default skip that
// guards against boundary shifts. See #246.
//
// A parcel-number prefix (白浜町甲402) is the one length difference that is
// allowed: it is not a typo but part of the number that the parcel search puts
// back on.
func (n *Impl) fuzzyMatchAllowsTwoStage(nctx *normalizeContext) (allowed bool, parcelPrefix string) {
	if len(nctx.State.BasicResults) == 0 {
		return false, ""
	}
	best := &nctx.State.BasicResults[0]
	inputTown := n.townPortion(nctx.Input.SearchAddr.Base)
	if inputTown == "" {
		return false, ""
	}
	if prefix := nctx.Input.SearchAddr.parcelNumberPrefix(); prefix != "" &&
		strings.TrimSuffix(inputTown, prefix) == matchedTownName(best) {
		return true, prefix
	}
	// A chome the input does not write came from its number section
	// (二本木137 → 二本木1丁目), so the number cannot be searched in it.
	if best.StructuredAddress.Chome != nil && !nctx.Input.SearchAddr.HasChome {
		return false, ""
	}
	// A number left between the chome and the number section belongs to
	// something else (1光栄荘:8), so what follows is not the lot.
	if strings.ContainsAny(nctx.Input.SearchAddr.AfterChome, "0123456789") {
		return false, ""
	}
	// The town is compared both as the search address holds it (大字深井新田 as
	// 深井新田) and as registered, which keeps a mistyped 大字 (大宇向町 against
	// 大字向町) within one substitution.
	return isPureSubstitution(inputTown, matchedTownName(best)) ||
		isPureSubstitution(inputTown, n.townPortion(best.MatchedAddress)), ""
}

// matchedTownName returns the town of a result in the form the search address
// holds it. The result carries the name as ABR registers it, 大字 and 字 markers
// and all, which the search address has had removed.
func matchedTownName(r *model.MatchedResult) string {
	name, _ := transform.TextForDB(derefString(r.StructuredAddress.OazaCho) + derefString(r.StructuredAddress.Koaza))
	return name
}

// consumedParcelPrefix reports whether the result is a parcel whose number starts
// with prefix, i.e. the prefix ended up in the answer rather than being dropped.
// Any of the kana spellings ABR records the prefix in counts as consumed.
func consumedParcelPrefix(results []model.MatchedResult, prefix string) bool {
	if len(results) == 0 || prefix == "" {
		return false
	}
	num1 := derefString(results[0].StructuredAddress.PrcNum1)
	for _, spelling := range util.KanaSpellings(prefix) {
		if strings.HasPrefix(num1, spelling) {
			return true
		}
	}
	return false
}

// noConnector is the の that joins a town or a number to the next number, in
// the katakana the search address holds it in.
// It is also a parcel-number prefix ABR records (ノ137).
const noConnector = "ノ"

// hiraganaNoBeforeNumber matches a の written in hiragana right before a number.
var hiraganaNoBeforeNumber = regexp.MustCompile(`の[0-9〇一二三四五六七八九十百千]`)

// droppedParcelPrefix reports whether the result leaves out a prefix the
// address wrote as part of its number.
// A の written in hiragana may only join the number to the town (ソの406), so an
// answer without it drops nothing.
// Written in katakana, ノ is a prefix or a koaza like any other.
func droppedParcelPrefix(results []model.MatchedResult, prefix, normalizedAddr string) bool {
	if prefix == noConnector && hiraganaNoBeforeNumber.MatchString(normalizedAddr) {
		return false
	}
	return !consumedParcelPrefix(results, prefix)
}

// townPortion returns the address portion after the city/ward boundary.
func (n *Impl) townPortion(addr string) string {
	end := n.cityBoundary.Find(addr)
	if end <= 0 || end >= len(addr) {
		return ""
	}
	return addr[end:]
}

// isPureSubstitution reports whether a and b have the same rune length and
// differ in at most maxTownTypos positions (i.e. no insertions or deletions).
// A small kana and its full-size form count as the same character.
func isPureSubstitution(a, b string) bool {
	ra, rb := []rune(a), []rune(b)
	if len(ra) == 0 || len(ra) != len(rb) {
		return false
	}
	diff := 0
	for i := range ra {
		if util.FullSizeKana(ra[i]) != util.FullSizeKana(rb[i]) {
			diff++
			if diff > maxTownTypos {
				return false
			}
		}
	}
	return true
}

// capScoresToFuzzy lowers each result's score to fuzzyScore when it exceeds it,
// so a detail resolved from a fuzzy (sub-1.0) town match never outranks an exact
// match.
func capScoresToFuzzy(results []model.MatchedResult, fuzzyScore float64) {
	for i := range results {
		if results[i].Score > fuzzyScore {
			results[i].Score = fuzzyScore
		}
	}
}
