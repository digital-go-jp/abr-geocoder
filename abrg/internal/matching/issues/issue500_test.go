package issues

import (
	"testing"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
)

// TestIssue500 covers ward names of three characters that the prefecture does not have.
// Issue #500: 都道府県に無い 3 文字以上の市区名が、別の市区に一致する
// https://github.com/digital-go-jp/abr-geocoder/issues/500
func TestIssue500(t *testing.T) {
	query := func(address string) model.MatchQuery {
		return model.MatchQuery{Address: address, Category: model.CategoryAll, Pref: "all", Limit: 1}
	}

	runNormalizeTests(t, []normalizeTestCase{
		{
			// 東京都 has no 城東区.
			// 江東区 and 台東区 are both one character away from it.
			name:                 "issue500-1 [東京都城東区] ward name alone",
			query:                query("東京都城東区"),
			wantMatchLevel:       model.MatchLevelPrefecture,
			wantMatchedAddress:   "東京都",
			wantUnmatchedAddress: []string{"城東区"},
			wantStructured:       map[string]any{FieldCity: nil},
		},
		{
			name:                 "issue500-2 [東京都城東区あいう1] town that neither nearby ward has",
			query:                query("東京都城東区あいう1"),
			wantMatchLevel:       model.MatchLevelPrefecture,
			wantMatchedAddress:   "東京都",
			wantUnmatchedAddress: []string{"城東区あいう1"},
			wantStructured:       map[string]any{FieldCity: nil},
		},
		{
			// 亀戸 is a town of 江東区 alone, which confirms the correction.
			name:               "issue500-3 [東京都城東区亀戸1] town found under one nearby ward",
			query:              query("東京都城東区亀戸1"),
			wantMatchLevel:     model.MatchLevelMachiazaDetail,
			wantMatchedAddress: "東京都江東区亀戸１丁目",
			wantStructured:     map[string]any{FieldCity: "江東区"},
		},
	})
}
