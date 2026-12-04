package issues

import (
	"testing"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
)

// TestIssue501 covers municipality names that ABR does not have.
// Issue #501: ABR に無い町村名の住所が、同じ郡の別の町村に一致する
// https://github.com/digital-go-jp/abr-geocoder/issues/501
func TestIssue501(t *testing.T) {
	query := func(address string) model.MatchQuery {
		return model.MatchQuery{Address: address, Category: model.CategoryAll, Pref: "all", Limit: 1}
	}

	runNormalizeTests(t, []normalizeTestCase{
		{
			// 上水内郡 has no 中条村.
			// 小川村 shares only the county and the last character with it.
			name:                 "issue501-1 [長野県上水内郡中条村２７６番地] village absent from the county",
			query:                query("長野県上水内郡中条村２７６番地"),
			wantMatchLevel:       model.MatchLevelPrefecture,
			wantMatchedAddress:   "長野県",
			wantUnmatchedAddress: []string{"上水内郡中条村276"},
			wantStructured:       map[string]any{FieldCity: nil},
		},
		{
			name:                 "issue501-2 [長崎県北松浦郡福島町福島炭鉱横内] town absent from the county",
			query:                query("長崎県北松浦郡福島町福島炭鉱横内"),
			wantMatchLevel:       model.MatchLevelPrefecture,
			wantMatchedAddress:   "長崎県",
			wantUnmatchedAddress: []string{"北松浦郡福島町福島炭鉱横内"},
			wantStructured:       map[string]any{FieldCity: nil},
		},
		{
			// 船橋市 is the only city of 千葉県 one character away from ●橋市.
			name:               "issue501-3 [千葉県●橋市] masked character with one city it can be",
			query:              query("千葉県●橋市"),
			wantMatchLevel:     model.MatchLevelCity,
			wantMatchedAddress: "千葉県船橋市",
			wantStructured:     map[string]any{FieldCity: "船橋市"},
		},
	})
}
