package matching

import (
	"context"
	"regexp"
	"strings"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/cache"
	"github.com/digital-go-jp/abr-geocoder/abrg/internal/matchlevel"
	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
)

// chiwariRe finds the first number of a lot number written as numbers joined by hyphens.
// Its group is that number.
var chiwariRe = regexp.MustCompile(`[^0-9-]([0-9]+)-[0-9]`)

// writtenChiwariRe finds a 地割 written with its word.
// Its groups are the 第 before the number, which may be empty, and the number.
var writtenChiwariRe = regexp.MustCompile(`(第?)([0-9]+)地割`)

// chiwariForms returns the part of normalizedAddr before its 地割, which ends with the oaza,
// and normalizedAddr with the 地割 written in the forms the address does not use.
// ABR records the koaza as "第23地割" or "23地割" depending on the town.
// An address may write either, or leave the word out and write "23-35" for lot 35 of 第23地割.
// It looks at the address part, which is everything before the first space.
func chiwariForms(normalizedAddr string) (string, []koazaForm) {
	addrPart, _, _ := strings.Cut(normalizedAddr, " ")
	if loc := writtenChiwariRe.FindStringSubmatchIndex(addrPart); loc != nil {
		// The address writes 第 when loc[2] != loc[3], so the other form drops it.
		other := normalizedAddr[loc[4]:loc[5]] + "地割"
		if loc[2] == loc[3] {
			other = "第" + other
		}
		head := normalizedAddr[:loc[0]]
		return head, []koazaForm{{addr: head + other + normalizedAddr[loc[1]:], koaza: other}}
	}

	loc := chiwariRe.FindStringSubmatchIndex(addrPart)
	if loc == nil {
		return "", nil
	}
	start, end := loc[2], loc[3]
	num := normalizedAddr[start:end]
	// The hyphen after the number goes away with it.
	head, tail := normalizedAddr[:start], normalizedAddr[end+1:]

	withDai, plain := "第"+num+"地割", num+"地割"
	return head, []koazaForm{{addr: head + withDai + tail, koaza: withDai}, {addr: head + plain + tail, koaza: plain}}
}

// recordedChiwari reports the forms in which the oaza that ends head records its 地割, with 第 and without.
// oazas are the oaza of the city that have 地割.
// The longest oaza is taken, so that 上飯岡 is not read as 飯岡.
func recordedChiwari(oazas []cache.ChiwariOaza, head string) (withDai, plain bool) {
	head = searchForm(head)

	longest := 0
	for _, o := range oazas {
		if len(o.Name) < longest || !strings.HasSuffix(head, o.Name) {
			continue
		}
		if len(o.Name) > longest {
			longest, withDai, plain = len(o.Name), false, false
		}
		if o.WithDai {
			withDai = true
		} else {
			plain = true
		}
	}
	return withDai, plain
}

// tryChiwariForms retries an address of 岩手県 that writes a 地割 in a form ABR does not record,
// so that "晴山23-35" matches the koaza 第２３地割 and "太田第2地割" the koaza ２地割.
// Only the forms that the oaza written before the 地割 records are tried.
//
// It returns nil when that oaza has no 地割 in the city of baseResults,
// when baseResults already reached the lot number,
// or when no form matches the 地割 of that number in the same city more strongly than baseResults.
func (n *Impl) tryChiwariForms(
	ctx context.Context,
	query model.MatchQuery,
	normalizedAddr string,
	form addressForm,
	baseResults []model.MatchedResult,
) ([]model.MatchedResult, error) {
	base, ok := strongestResult(baseResults)
	if !ok {
		return nil, nil
	}
	oazas := n.chiwariOazas[derefString(base.IDs.LgCode)]
	if oazas == nil {
		return nil, nil
	}
	// The lot number is found as written, so the address needs no other form.
	if matchlevel.Detail(base.MatchLevel) > chomeDetail {
		return nil, nil
	}
	head, forms := chiwariForms(normalizedAddr)
	if forms == nil {
		return nil, nil
	}
	withDai, plain := recordedChiwari(oazas, head)

	for _, f := range forms {
		recorded := plain
		if strings.HasPrefix(f.koaza, "第") {
			recorded = withDai
		}
		if !recorded {
			continue
		}
		// Only the 地割 as written is accepted, so the fuzzy search has nothing to add.
		results, err := n.matchNormalized(ctx, query, f.addr, form, true)
		if err != nil {
			return nil, err
		}
		best, ok := strongestResult(results)
		if !ok || derefString(best.StructuredAddress.Koaza) != f.koaza {
			continue
		}
		if derefString(best.IDs.LgCode) != derefString(base.IDs.LgCode) || compareResultStrength(best, base) >= 0 {
			continue
		}
		return results, nil
	}
	return nil, nil
}
