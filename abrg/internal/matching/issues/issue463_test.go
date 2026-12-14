package issues

import (
	"testing"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
)

// TestIssue463 covers towns written with a variant form of a character ABR records in another form.
// Issue #463: 異体字の変換表で解決（変換）されない文字を含む町字(大字・小字)が「abrg match -c basic」でマッチせず、match_level が city になるケースがある
// https://github.com/digital-go-jp/abr-geocoder/issues/463
func TestIssue463(t *testing.T) {
	query := func(address string) model.MatchQuery {
		return model.MatchQuery{Address: address, Category: model.CategoryBasic, Pref: "all", Limit: 1}
	}

	runNormalizeTests(t, []normalizeTestCase{
		{
			// ABR records 鷗島町.
			// lg_code=151025 machiaza_id=0026000
			name:                 "issue463-1 [新潟県新潟市東区鴎島町] 鴎 for 鷗",
			query:                query("新潟県新潟市東区鴎島町"),
			wantMatchLevel:       model.MatchLevelMachiaza,
			wantMatchedAddress:   "新潟県新潟市東区鷗島町",
			wantUnmatchedAddress: nil,
			wantStructured:       map[string]any{FieldOazaCho: "鷗島町"},
		},
		{
			// ABR records 小曾根町.
			// lg_code=102032 machiaza_id=0018000
			name:                 "issue463-2 [群馬県桐生市小曽根町] 曽 for 曾",
			query:                query("群馬県桐生市小曽根町"),
			wantMatchLevel:       model.MatchLevelMachiaza,
			wantMatchedAddress:   "群馬県桐生市小曾根町",
			wantUnmatchedAddress: nil,
			wantStructured:       map[string]any{FieldOazaCho: "小曾根町"},
		},
		{
			// ABR records 大𡉻.
			// 南方町大嶽 is another town, one character away.
			// lg_code=042129
			name:                 "issue463-3 [宮城県登米市南方町大埣] 埣 for 𡉻",
			query:                query("宮城県登米市南方町大埣"),
			wantMatchLevel:       model.MatchLevelMachiaza,
			wantMatchedAddress:   "宮城県登米市南方町大𡉻",
			wantUnmatchedAddress: nil,
			wantStructured:       map[string]any{FieldOazaCho: "南方町大𡉻"},
		},
		{
			// ABR records 杤原 here and 栃本 in 豊田市志賀町.
			// lg_code=282014 machiaza_id=0093000
			name:                 "issue463-4 [兵庫県姫路市安富町栃原] 栃 for 杤",
			query:                query("兵庫県姫路市安富町栃原"),
			wantMatchLevel:       model.MatchLevelMachiaza,
			wantMatchedAddress:   "兵庫県姫路市安富町杤原",
			wantUnmatchedAddress: nil,
			wantStructured:       map[string]any{FieldOazaCho: "安富町杤原"},
		},
		{
			// 斎 and 斉 are different characters, and ABR records both 齋木 and 斉木 in one city.
			// They are not folded, so the address stays at the city.
			name:                 "issue463-6 [愛知県西尾市斎藤町下側] 斎 for 斉 is not folded",
			query:                query("愛知県西尾市斎藤町下側"),
			wantMatchLevel:       model.MatchLevelCity,
			wantMatchedAddress:   "愛知県西尾市",
			wantUnmatchedAddress: []string{"斎藤町下側"},
			wantStructured:       map[string]any{FieldOazaCho: nil},
		},
		{
			// 付 and 附 are different characters, so the fuzzy search still answers.
			// lg_code=232327 machiaza_id=0039115
			name:                 "issue463-5 [愛知県愛西市立田町西郷付] 付 for 附 stays a fuzzy match",
			query:                query("愛知県愛西市立田町西郷付"),
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "愛知県愛西市立田町西郷附",
			wantUnmatchedAddress: nil,
			wantStructured:       map[string]any{FieldKoaza: "西郷附"},
		},
	})
}
