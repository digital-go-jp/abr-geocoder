package matching

import (
	"context"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/matchlevel"
	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
	"github.com/digital-go-jp/abr-geocoder/abrg/internal/transform"
)

// numberedKoazaRe finds a koaza named by a number, directly followed by the lot number.
// Its group is the koaza.
var numberedKoazaRe = regexp.MustCompile(`(?:^|[^0-9第-])(第[0-9]+号|[0-9]+[号字])[0-9]`)

// kanjiNumerals are the kanji an address or ABR writes a koaza number in.
const kanjiNumerals = "〇一二三四五六七八九十百壱弐参拾"

// numberedBuRe finds a koaza named by a number and written N部 or Nの部, directly followed by the lot number.
// A number after a hyphen belongs to the lot number.
// Its groups are the koaza and its number.
var numberedBuRe = regexp.MustCompile(`(?:^|[^0-9` + kanjiNumerals + `-])(([0-9` + kanjiNumerals + `]+)[のノ]?部)[0-9]`)

// kanjiDigits writes each arabic digit as a kanji.
var kanjiDigits = strings.NewReplacer("0", "〇", "1", "一", "2", "二", "3", "三", "4", "四", "5", "五", "6", "六", "7", "七", "8", "八", "9", "九")

// koazaForm is an address with its numbered koaza written in one form.
type koazaForm struct {
	addr  string
	koaza string
}

// numberedKoazaForms returns the numbered koaza that normalizedAddr writes before the lot number,
// and the address with that koaza written in each of the other forms.
// ABR names a numbered koaza "23字", "第23号" or "23号" depending on the town,
// while an address may write any of the three.
// ABR names a koaza written "23部" or "23の部" "23部", "23字" or the number alone.
// The number alone is written in kanji, which keeps it apart from the lot number.
// It looks at the address part, which is everything before the first space.
func numberedKoazaForms(normalizedAddr string) (string, []koazaForm) {
	addrPart, _, _ := strings.Cut(normalizedAddr, " ")
	if !strings.ContainsAny(addrPart, "号字部") {
		return "", nil
	}
	loc := numberedKoazaRe.FindStringSubmatchIndex(addrPart)
	bu := loc == nil
	if bu {
		loc = numberedBuRe.FindStringSubmatchIndex(addrPart)
	}
	if loc == nil {
		return "", nil
	}
	start, end := loc[2], loc[3]
	written := normalizedAddr[start:end]
	var candidates []string
	if bu {
		num, _ := transform.KanjiToArabic(normalizedAddr[loc[4]:loc[5]])
		candidates = []string{num + "部", kanjiDigits.Replace(num), num + "字"}
	} else {
		num := strings.Trim(written, "第号字")
		candidates = []string{num + "字", "第" + num + "号", num + "号"}
	}

	var forms []koazaForm
	for _, koaza := range candidates {
		if koazaKey(koaza) != koazaKey(written) {
			forms = append(forms, koazaForm{addr: normalizedAddr[:start] + koaza + normalizedAddr[end:], koaza: koaza})
		}
	}
	return written, forms
}

// koazaKey returns a koaza name in the form names are compared in,
// whichever numerals and width it is written in.
func koazaKey(name string) string {
	key, _ := transform.TextForDB(name)
	return key
}

// endsWithKoaza reports whether name ends with the numbered koaza.
// A koaza name may put a prefix before the number, as in "八ケ山弐部".
// "第23号" does not end with the koaza "23号", which is another form.
func endsWithKoaza(name, koaza string) bool {
	prefix, found := strings.CutSuffix(koazaKey(name), koazaKey(koaza))
	if !found || koaza == "" {
		return false
	}
	last, _ := utf8.DecodeLastRuneInString(prefix)
	return last != '第' && !unicode.IsDigit(last)
}

// tryNumberedKoazaForms retries an address that writes a numbered koaza in a form other than its name in ABR,
// so that "下番第23号2-14" matches the koaza 23字.
//
// It returns nil when the address has no such koaza, when baseResults matched the koaza or an oaza as written,
// or when no other form matches a koaza of that name in the same city.
// A form has to match at least as strongly as baseResults,
// and more strongly when baseResults already matched the koaza in that form.
// Of the forms that do, it returns the one matched to the most detailed level,
// since ABR may have one koaza under two names and keep the lots under one.
func (n *Impl) tryNumberedKoazaForms(
	ctx context.Context,
	query model.MatchQuery,
	normalizedAddr string,
	form addressForm,
	baseResults []model.MatchedResult,
) ([]model.MatchedResult, error) {
	written, forms := numberedKoazaForms(normalizedAddr)
	if forms == nil {
		return nil, nil
	}
	base, hasBase := strongestResult(baseResults)
	baseKoaza := derefString(base.StructuredAddress.Koaza)
	if hasBase && (endsWithKoaza(baseKoaza, written) || baseKoaza == "" && endsWithKoaza(derefString(base.StructuredAddress.OazaCho), written)) {
		return nil, nil
	}

	var bestResults []model.MatchedResult
	var best model.MatchedResult
	for _, f := range forms {
		results, err := n.matchWithWardExpansion(ctx, query, f.addr, form)
		if err != nil {
			return nil, err
		}
		top, ok := strongestResult(results)
		if !ok || !endsWithKoaza(derefString(top.StructuredAddress.Koaza), f.koaza) {
			continue
		}
		if hasBase {
			if derefString(top.IDs.LgCode) != derefString(base.IDs.LgCode) {
				continue
			}
			strength := compareResultStrength(top, base)
			if strength > 0 || strength == 0 && endsWithKoaza(baseKoaza, f.koaza) {
				continue
			}
		}
		if bestResults == nil || matchlevel.Detail(top.MatchLevel) > matchlevel.Detail(best.MatchLevel) {
			bestResults, best = results, top
		}
	}
	return bestResults, nil
}
