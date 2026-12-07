package matching

import (
	"context"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/char"
	"github.com/digital-go-jp/abr-geocoder/abrg/internal/matchlevel"
	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
	"github.com/digital-go-jp/abr-geocoder/abrg/internal/normalize"
	"github.com/digital-go-jp/abr-geocoder/abrg/internal/util"
)

const chomeSuffix = "丁目"

var (
	// chomeDetail is the detail of a match that reaches a chome.
	chomeDetail = matchlevel.Detail(model.MatchLevelMachiazaDetail)

	// lotBeforeTextPattern splits the text after a chome into the lot number it starts with and the text that follows.
	// A hyphen may come before the lot number, and another between the lot number and the text.
	lotBeforeTextPattern = regexp.MustCompile(`^-?([0-9]+(?:-[0-9]+)*)?(-?)([^0-9-].*)$`)

	// floorPattern matches the floor mark F right after a number (3F, 3F山田ビル).
	floorPattern = regexp.MustCompile(`^[Ff]([^A-Za-z]|$)`)
)

// splitAfterChome puts a space where the address ends and other text begins after the first chome.
// Only the address part, which is everything before the first space, is split.
// A lot number that runs into a name stays with the chome (3丁目235エクセル becomes 3丁目235 エクセル).
// Any other text is split off right after 丁目 (2丁目字西浦1417 becomes 2丁目 字西浦1417).
// A number that the text gives a unit to is split off the same way (1丁目37号, 1丁目2階).
// A hyphen at either end of the lot number is dropped (3丁目-2-17パレス becomes 3丁目2-17 パレス, 3丁目16-タワー becomes 3丁目16 タワー).
// It reports false when only a lot number follows the chome.
func splitAfterChome(normalizedAddr string) (string, bool) {
	addrPart, _, _ := strings.Cut(normalizedAddr, " ")
	chomeEnd := strings.Index(addrPart, chomeSuffix)
	if chomeEnd <= 0 {
		return "", false
	}
	if last, _ := utf8.DecodeLastRuneInString(addrPart[:chomeEnd]); !char.IsASCIIDigit(last) && !util.IsKanjiNumeral(last) {
		return "", false
	}
	chomeEnd += len(chomeSuffix)
	m := lotBeforeTextPattern.FindStringSubmatch(addrPart[chomeEnd:])
	if m == nil {
		return "", false
	}
	lot, hyphen, text := m[1], m[2], m[3]
	rest := text + normalizedAddr[len(addrPart):]
	// A hyphen separates the number from the text, so the text is neither its unit nor its floor mark (16-区民センター, 3-F棟).
	if lot != "" && (hyphen != "" || !normalize.SameAddressToken(text) && !floorPattern.MatchString(text)) {
		return normalizedAddr[:chomeEnd] + lot + " " + rest, true
	}
	return normalizedAddr[:chomeEnd] + " " + lot + rest, true
}

// tryAfterChomeSplit retries an address that writes text right after a chome with the text split off.
// The text keeps the town lookup from finding the chome (守山5丁目字仁王ケ町146-7),
// or is dropped from the unmatched part when the chome is found (北4条西6丁目自治会館5F).
// The retry is taken when it matches deeper than baseResults.
// It is also taken when it matches the same machiaza, since it then reports the text as written.
// It returns nil when the retry does not apply or is not taken.
func (n *Impl) tryAfterChomeSplit(
	ctx context.Context,
	query model.MatchQuery,
	normalizedAddr string,
	form addressForm,
	baseResults []model.MatchedResult,
) ([]model.MatchedResult, error) {
	base, hasBase := strongestResult(baseResults)
	if hasBase && (matchlevel.Detail(base.MatchLevel) > chomeDetail || nameContinuesAfterChome(base.MatchedAddress)) {
		return nil, nil
	}
	split, ok := splitAfterChome(normalizedAddr)
	if !ok {
		return nil, nil
	}

	// The fuzzy search is skipped, so the retry matches only the chome as written.
	results, err := n.matchNormalized(ctx, query, split, form, true)
	if err != nil {
		return nil, err
	}
	best, ok := strongestResult(results)
	if !ok || matchlevel.Detail(best.MatchLevel) < chomeDetail {
		return nil, nil
	}
	if hasBase && matchlevel.Detail(best.MatchLevel) <= matchlevel.Detail(base.MatchLevel) && !sameMachiaza(best, base) {
		return nil, nil
	}
	return results, nil
}

// nameContinuesAfterChome reports whether a matched town name goes on after its chome (京町八丁目横町).
func nameContinuesAfterChome(matchedAddress string) bool {
	_, after, ok := strings.Cut(matchedAddress, chomeSuffix)
	return ok && after != ""
}

// sameMachiaza reports whether a and b match the same machiaza record.
func sameMachiaza(a, b model.MatchedResult) bool {
	return derefString(a.IDs.LgCode) == derefString(b.IDs.LgCode) &&
		derefString(a.IDs.MachiazaID) == derefString(b.IDs.MachiazaID)
}
