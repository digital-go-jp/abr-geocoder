package issues

import (
	"testing"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
)

// TestIssue462 covers towns whose name ends in hiragana or katakana.
// Issue #462: 町字(大字・小字)の末尾がひらがな・カタカナの町字がマッチせず、match_level が city になるケースがある
// https://github.com/digital-go-jp/abr-geocoder/issues/462
func TestIssue462(t *testing.T) {
	query := func(address string, category model.Category) model.MatchQuery {
		return model.MatchQuery{Address: address, Category: category, Pref: "all", Limit: 1}
	}

	runNormalizeTests(t, []normalizeTestCase{
		{
			// lg_code=232378 machiaza_id=0037101
			name:                 "issue462-1 [愛知県あま市花長うしや] koaza in hiragana",
			query:                query("愛知県あま市花長うしや", model.CategoryBasic),
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "愛知県あま市花長うしや",
			wantUnmatchedAddress: nil,
			wantStructured:       map[string]any{FieldOazaCho: "花長", FieldKoaza: "うしや"},
		},
		{
			// lg_code=232327 machiaza_id=0039125
			name:                 "issue462-2 [愛知県愛西市立田町二反カケ] koaza ending in katakana",
			query:                query("愛知県愛西市立田町二反カケ", model.CategoryBasic),
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "愛知県愛西市立田町二反カケ",
			wantUnmatchedAddress: nil,
			wantStructured:       map[string]any{FieldOazaCho: "立田町", FieldKoaza: "二反カケ"},
		},
		{
			// 立田町 is a town of its own, and ギロ is a koaza of it.
			// lg_code=232327
			name:                 "issue462-3 [愛知県愛西市立田町ギロ] katakana koaza of a town that also stands alone",
			query:                query("愛知県愛西市立田町ギロ", model.CategoryBasic),
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "愛知県愛西市立田町ギロ",
			wantUnmatchedAddress: nil,
			wantStructured:       map[string]any{FieldOazaCho: "立田町", FieldKoaza: "ギロ"},
		},
		{
			// lg_code=382060 machiaza_id=0118000
			name:                 "issue462-4 [愛媛県西条市ひうち] town in hiragana",
			query:                query("愛媛県西条市ひうち", model.CategoryAll),
			wantMatchLevel:       model.MatchLevelMachiaza,
			wantMatchedAddress:   "愛媛県西条市ひうち",
			wantUnmatchedAddress: nil,
			wantStructured:       map[string]any{FieldOazaCho: "ひうち"},
		},
	})
}
