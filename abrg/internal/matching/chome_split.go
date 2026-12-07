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

// firstChomeEnd returns the index right after the first chome in addrPart.
// It reports false when addrPart has no chome.
func firstChomeEnd(addrPart string) (int, bool) {
	chomeEnd := strings.Index(addrPart, chomeSuffix)
	if chomeEnd <= 0 {
		return 0, false
	}
	if last, _ := utf8.DecodeLastRuneInString(addrPart[:chomeEnd]); !char.IsASCIIDigit(last) && !util.IsKanjiNumeral(last) {
		return 0, false
	}
	return chomeEnd + len(chomeSuffix), true
}

// splitAfterChome puts a space where the address ends and other text begins after the first chome.
// Only the address part, which is everything before the first space, is split.
// A lot number that runs into a name stays with the chome (3丁目235エクセル becomes 3丁目235 エクセル).
// Any other text is split off right after 丁目 (2丁目字西浦1417 becomes 2丁目 字西浦1417).
// A number that the text gives a unit to is split off the same way (1丁目37号, 1丁目2階).
// A hyphen at either end of the lot number is dropped (3丁目-2-17パレス becomes 3丁目2-17 パレス, 3丁目16-タワー becomes 3丁目16 タワー).
// It reports false when only a lot number follows the chome.
func splitAfterChome(normalizedAddr string) (string, bool) {
	addrPart, _, _ := strings.Cut(normalizedAddr, " ")
	chomeEnd, ok := firstChomeEnd(addrPart)
	if !ok {
		return "", false
	}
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

// splitAfterMatchedName puts a space right after the town name that matchedAddress ends with.
// The name is the chome, and the text after it when the town name goes on (二丁目富永町).
// When the address part writes other text after its first chome, the space goes right after the chome.
// It reports false when the address part has no chome or nothing follows the name.
func splitAfterMatchedName(normalizedAddr, matchedAddress string) (string, bool) {
	addrPart, _, _ := strings.Cut(normalizedAddr, " ")
	nameEnd, ok := firstChomeEnd(addrPart)
	if !ok {
		return "", false
	}
	// A town name written another way than the matched one is split off with the text (四丁目中之町 matched to 二丁目西町).
	if after := nameAfterChome(matchedAddress); strings.HasPrefix(addrPart[nameEnd:], after) {
		nameEnd += len(after)
	}
	if nameEnd == len(addrPart) {
		return "", false
	}
	return normalizedAddr[:nameEnd] + " " + normalizedAddr[nameEnd:], true
}

// tryAfterChomeSplit retries an address that writes text right after a chome with the text split off.
// The text keeps the town lookup from finding the chome (守山5丁目字仁王ケ町146-7),
// or is dropped from the unmatched part when the chome is found (北4条西6丁目自治会館5F).
// The retry is taken when it matches deeper than baseResults.
// It is also taken when it matches the same machiaza, since it then reports the text as written.
// When it is not taken, an address whose town is already found is retried with the fuzzy search, so the dropped text is reported as unmatched.
// It returns nil when no retry applies or is taken.
func (n *Impl) tryAfterChomeSplit(
	ctx context.Context,
	query model.MatchQuery,
	normalizedAddr string,
	form addressForm,
	baseResults []model.MatchedResult,
) ([]model.MatchedResult, error) {
	base, hasBase := strongestResult(baseResults)
	if hasBase && matchlevel.Detail(base.MatchLevel) > chomeDetail {
		return nil, nil
	}
	// Splitting right after the chome would cut a town name that goes on after it.
	if !hasBase || !nameContinuesAfterChome(base.MatchedAddress) {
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
		if ok && matchlevel.Detail(best.MatchLevel) >= chomeDetail &&
			(!hasBase || matchlevel.Detail(best.MatchLevel) > matchlevel.Detail(base.MatchLevel) || sameMachiaza(best, base)) {
			return results, nil
		}
		if ok && hasBase && sameTown(best, base) {
			return results, nil
		}
	}
	// A result that reports unmatched text has not dropped the text after the town name.
	if !hasBase || base.IDs.MachiazaID == nil || len(base.UnmatchedAddress) > 0 {
		return nil, nil
	}
	return n.retryKeepingTown(ctx, query, normalizedAddr, form, base)
}

// retryKeepingTown retries an address whose town was found by the fuzzy search, with the text after the town name split off.
// The fuzzy search drops that text from the unmatched part (北狭通三丁目24番屋敷 matched to 北長狭通３丁目).
// The search address keeps no text that follows a chome with no separator, so the first match cannot report it.
// The retry is taken only when it matches the same town at the same level and reports unmatched text.
// It then changes nothing but the unmatched part.
func (n *Impl) retryKeepingTown(
	ctx context.Context,
	query model.MatchQuery,
	normalizedAddr string,
	form addressForm,
	base model.MatchedResult,
) ([]model.MatchedResult, error) {
	split, ok := splitAfterMatchedName(normalizedAddr, base.MatchedAddress)
	if !ok {
		return nil, nil
	}
	results, err := n.matchNormalized(ctx, query, split, form, false)
	if err != nil {
		return nil, err
	}
	if best, ok := strongestResult(results); !ok || !sameTown(best, base) || len(best.UnmatchedAddress) == 0 {
		return nil, nil
	}
	return results, nil
}

// nameAfterChome returns the part of a matched town name after its chome (横町 of 京町八丁目横町), or "" when there is none.
func nameAfterChome(matchedAddress string) string {
	_, after, _ := strings.Cut(matchedAddress, chomeSuffix)
	return after
}

// nameContinuesAfterChome reports whether a matched town name goes on after its chome (京町八丁目横町).
func nameContinuesAfterChome(matchedAddress string) bool {
	return nameAfterChome(matchedAddress) != ""
}

// sameMachiaza reports whether a and b match the same machiaza record.
func sameMachiaza(a, b model.MatchedResult) bool {
	return derefString(a.IDs.LgCode) == derefString(b.IDs.LgCode) &&
		derefString(a.IDs.MachiazaID) == derefString(b.IDs.MachiazaID)
}

// sameTown reports whether a and b match the same machiaza record at the same level.
// Results that stop above a machiaza match no town.
func sameTown(a, b model.MatchedResult) bool {
	return a.IDs.MachiazaID != nil && a.MatchLevel == b.MatchLevel && sameMachiaza(a, b)
}
