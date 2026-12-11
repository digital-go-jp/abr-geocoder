package matching

import (
	"context"
	"regexp"
	"strings"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
)

// numberedKoazaRe finds a koaza named by a number, directly followed by the lot number.
// Its group is the koaza.
var numberedKoazaRe = regexp.MustCompile(`(?:^|[^0-9第-])(第[0-9]+号|[0-9]+[号字])[0-9]`)

// koazaForm is an address with its numbered koaza written in one form.
type koazaForm struct {
	addr  string
	koaza string
}

// numberedKoazaForms returns the numbered koaza that normalizedAddr writes before the lot number,
// and the address with that koaza written in each of the other forms.
// ABR records a numbered koaza as "23字", "第23号" or "23号" depending on the town,
// while an address may write any of the three.
// It looks at the address part, which is everything before the first space.
func numberedKoazaForms(normalizedAddr string) (string, []koazaForm) {
	addrPart, _, _ := strings.Cut(normalizedAddr, " ")
	if !strings.ContainsAny(addrPart, "号字") {
		return "", nil
	}
	loc := numberedKoazaRe.FindStringSubmatchIndex(addrPart)
	if loc == nil {
		return "", nil
	}
	start, end := loc[2], loc[3]
	written := normalizedAddr[start:end]
	num := strings.Trim(written, "第号字")

	var forms []koazaForm
	for _, koaza := range []string{num + "字", "第" + num + "号", num + "号"} {
		if koaza != written {
			forms = append(forms, koazaForm{addr: normalizedAddr[:start] + koaza + normalizedAddr[end:], koaza: koaza})
		}
	}
	return written, forms
}

// tryNumberedKoazaForms retries an address that writes a numbered koaza in a form ABR does not record,
// so that "下番第23号2-14" matches the koaza 23字.
//
// It returns nil when the address has no such koaza, when baseResults matched the koaza as written,
// or when no other form matches a koaza of that name in the same city at least as strongly as baseResults.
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
	if hasBase && derefString(base.StructuredAddress.Koaza) == written {
		return nil, nil
	}

	for _, f := range forms {
		results, err := n.matchWithWardExpansion(ctx, query, f.addr, form)
		if err != nil {
			return nil, err
		}
		best, ok := strongestResult(results)
		if !ok || derefString(best.StructuredAddress.Koaza) != f.koaza {
			continue
		}
		if hasBase && (derefString(best.IDs.LgCode) != derefString(base.IDs.LgCode) || compareResultStrength(best, base) > 0) {
			continue
		}
		return results, nil
	}
	return nil, nil
}
