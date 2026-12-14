package issues

import (
	"testing"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
)

// TestIssue493 covers two-character ward names that the prefecture does not have.
// Issue #493: 都道府県に無い 2 文字の区名が、別の区に一致する
// https://github.com/digital-go-jp/abr-geocoder/issues/493
func TestIssue493(t *testing.T) {
	query := func(address, pref string) model.MatchQuery {
		return model.MatchQuery{Address: address, Category: model.CategoryAll, Pref: pref, Limit: 1}
	}

	runNormalizeTests(t, []normalizeTestCase{
		{
			// 東京都 has no 中区.
			// 港区 differs from it by one character.
			name:                 "issue493-1 [中区日本大通1 pref=13] ward absent from the given prefecture",
			query:                query("中区日本大通1", "13"),
			wantMatchLevel:       model.MatchLevelPrefecture,
			wantMatchedAddress:   "東京都",
			wantUnmatchedAddress: []string{"中区日本大通1"},
			wantStructured:       map[string]any{FieldCity: nil},
		},
		{
			name:                 "issue493-2 [東京都中区日本大通1] ward absent from the written prefecture",
			query:                query("東京都中区日本大通1", "all"),
			wantMatchLevel:       model.MatchLevelPrefecture,
			wantMatchedAddress:   "東京都",
			wantUnmatchedAddress: []string{"中区日本大通1"},
			wantStructured:       map[string]any{FieldCity: nil},
		},
		{
			// 港区 and 北区 are equally close to 西区.
			name:                 "issue493-3 [東京都西区日本大通1] ward absent from the written prefecture",
			query:                query("東京都西区日本大通1", "all"),
			wantMatchLevel:       model.MatchLevelPrefecture,
			wantMatchedAddress:   "東京都",
			wantUnmatchedAddress: []string{"西区日本大通1"},
			wantStructured:       map[string]any{FieldCity: nil},
		},
		{
			name:                 "issue493-4 [東京都中区] ward name alone",
			query:                query("東京都中区", "all"),
			wantMatchLevel:       model.MatchLevelPrefecture,
			wantMatchedAddress:   "東京都",
			wantUnmatchedAddress: []string{"中区"},
			wantStructured:       map[string]any{FieldCity: nil},
		},
		{
			// A town found under the nearby city confirms the correction.
			// lg_code=112232 machiaza_id=0003001
			name:                 "issue493-5 [埼玉県●市中央1] masked two-character name with its town",
			query:                query("埼玉県●市中央1", "all"),
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "埼玉県蕨市中央１丁目",
			wantUnmatchedAddress: nil,
			wantStructured:       map[string]any{FieldCity: "蕨市"},
		},
		{
			name:                 "issue493-6 [三重県●市] masked two-character name alone",
			query:                query("三重県●市", "all"),
			wantMatchLevel:       model.MatchLevelPrefecture,
			wantMatchedAddress:   "三重県",
			wantUnmatchedAddress: []string{"●市"},
			wantStructured:       map[string]any{FieldCity: nil},
		},
	})
}
