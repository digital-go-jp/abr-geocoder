package issues

import (
	"testing"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
)

// TestIssue457 covers an address starting with a ward name when the query names a prefecture.
// 中区 is a ward of 横浜市 (lg_code=141046) and of cities in other prefectures.
// The city is supplied from the cities of the given prefecture alone.
// Issue #457: 都道府県を指定すると区名から始まる住所に市名を補わない
// https://github.com/digital-go-jp/abr-geocoder/issues/457
func TestIssue457(t *testing.T) {
	query := func(address, pref string) model.MatchQuery {
		return model.MatchQuery{Address: address, Category: model.CategoryAll, Pref: pref, Limit: 1}
	}

	runNormalizeTests(t, []normalizeTestCase{
		{
			name:                 "issue457-1 [中区日本大通1] pref 14",
			query:                query("中区日本大通1", "14"),
			wantMatchLevel:       model.MatchLevelMachiaza,
			wantMatchedAddress:   "神奈川県横浜市中区日本大通",
			wantUnmatchedAddress: []string{"1"},
			wantStructured:       map[string]any{FieldPref: "神奈川県", FieldCity: "横浜市", FieldWard: "中区"},
		},
		{
			// 愛知県 has one 中区, in 名古屋市, and it has no 日本大通.
			name:                 "issue457-2 [中区日本大通1] pref 23",
			query:                query("中区日本大通1", "23"),
			wantMatchLevel:       model.MatchLevelCity,
			wantMatchedAddress:   "愛知県名古屋市中区",
			wantUnmatchedAddress: []string{"日本大通1"},
			wantStructured:       map[string]any{FieldPref: "愛知県", FieldCity: "名古屋市", FieldWard: "中区"},
		},
		{
			name:                 "issue457-3 [中区日本大通1] no pref",
			query:                query("中区日本大通1", model.All),
			wantMatchLevel:       model.MatchLevelMachiaza,
			wantMatchedAddress:   "神奈川県横浜市中区日本大通",
			wantUnmatchedAddress: []string{"1"},
			wantStructured:       map[string]any{FieldPref: "神奈川県", FieldCity: "横浜市", FieldWard: "中区"},
		},
	})
}
