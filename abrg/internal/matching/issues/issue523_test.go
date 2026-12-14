package issues

import (
	"testing"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
)

// TestIssue523 covers a name registered as two machiaza, with and without 大字, that both hold parcels.
// lg_code=132241 has 貝取 (machiaza_id=0009000) and 大字貝取 (machiaza_id=0030000).
// When no lot tells the two apart, the one written in the address is chosen.
// Issue #523: 大字の有無が異なる同名の町字で、番号で決定できない住所が入力の表記と異なる町字に一致する
// https://github.com/digital-go-jp/abr-geocoder/issues/523
func TestIssue523(t *testing.T) {
	query := func(address string) model.MatchQuery {
		return model.MatchQuery{
			Address:  address,
			Category: model.CategoryAll,
			Pref:     "all",
			Limit:    1,
		}
	}

	runNormalizeTests(t, []normalizeTestCase{
		{
			name:               "issue523-1 [東京都多摩市貝取] no lot, written without 大字",
			query:              query("東京都多摩市貝取"),
			wantMatchLevel:     model.MatchLevelMachiaza,
			wantMatchedAddress: "東京都多摩市貝取",
			wantStructured:     map[string]any{FieldOazaCho: "貝取"},
		},
		{
			name:               "issue523-2 [東京都多摩市大字貝取] no lot, written with 大字",
			query:              query("東京都多摩市大字貝取"),
			wantMatchLevel:     model.MatchLevelMachiaza,
			wantMatchedAddress: "東京都多摩市大字貝取",
			wantStructured:     map[string]any{FieldOazaCho: "大字貝取"},
		},
		{
			name:                 "issue523-3 [東京都多摩市貝取５３番地の１] lot in neither, written without 大字",
			query:                query("東京都多摩市貝取５３番地の１"),
			wantMatchLevel:       model.MatchLevelMachiaza,
			wantMatchedAddress:   "東京都多摩市貝取",
			wantUnmatchedAddress: []string{"53-1"},
		},
		{
			name:                 "issue523-4 [東京都多摩市大字貝取５３番地の１] lot in neither, written with 大字",
			query:                query("東京都多摩市大字貝取５３番地の１"),
			wantMatchLevel:       model.MatchLevelMachiaza,
			wantMatchedAddress:   "東京都多摩市大字貝取",
			wantUnmatchedAddress: []string{"53-1"},
		},
		{
			// The lot is in 大字貝取 alone, so the lot decides over the spelling.
			name:                 "issue523-5 [東京都多摩市貝取１７５４番地の１] lot in the one written otherwise",
			query:                query("東京都多摩市貝取１７５４番地の１"),
			wantMatchLevel:       model.MatchLevelParcel,
			wantMatchedAddress:   "東京都多摩市大字貝取1754-1",
			wantUnmatchedAddress: nil,
		},
	})
}
