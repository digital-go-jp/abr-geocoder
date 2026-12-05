package issues

import (
	"testing"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
)

// TestIssue502 covers town names that continue after the chome with a number between 第 and 号.
// Issue #502: 丁目の後ろに「第N号」が続く町字名が、地番の無い住所で一致しない
// https://github.com/digital-go-jp/abr-geocoder/issues/502
func TestIssue502(t *testing.T) {
	query := func(address string) model.MatchQuery {
		return model.MatchQuery{Address: address, Category: model.CategoryAll, Pref: "all", Limit: 1}
	}

	runNormalizeTests(t, []normalizeTestCase{
		{
			// lg_code=182044 machiaza_id=0064103
			name:                 "issue502-1 [福井県小浜市山王前一丁目第22号] no lot number",
			query:                query("福井県小浜市山王前一丁目第22号"),
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "福井県小浜市山王前一丁目第２２号",
			wantUnmatchedAddress: nil,
			wantStructured:       map[string]any{FieldChome: nil, FieldKoaza: "一丁目第２２号"},
		},
		{
			// lg_code=182044 machiaza_id=0064103
			name:                 "issue502-2 [福井県小浜市山王前一丁目第22号1番地] lot number follows",
			query:                query("福井県小浜市山王前一丁目第22号1番地"),
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "福井県小浜市山王前一丁目第２２号",
			wantUnmatchedAddress: []string{"1"},
			wantStructured:       map[string]any{FieldChome: nil, FieldKoaza: "一丁目第２２号"},
		},
		{
			// lg_code=182044 machiaza_id=0064001
			name:                 "issue502-3 [福井県小浜市山王前一丁目] chome alone",
			query:                query("福井県小浜市山王前一丁目"),
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "福井県小浜市山王前一丁目",
			wantUnmatchedAddress: nil,
			wantStructured:       map[string]any{FieldChome: "一丁目", FieldKoaza: nil},
		},
		{
			// 虎ノ門一丁目 has no koaza.
			// lg_code=131032 machiaza_id=0029001
			name:                 "issue502-4 [東京都港区虎ノ門一丁目第22号] no such koaza",
			query:                query("東京都港区虎ノ門一丁目第22号"),
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "東京都港区虎ノ門１丁目",
			wantUnmatchedAddress: []string{"第-22"},
			wantStructured:       map[string]any{FieldChome: "１丁目", FieldKoaza: nil},
		},
		{
			// lg_code=182044 machiaza_id=0064103
			name:                 "issue502-5 [福井県小浜市山王前一丁目第22号] parcel category",
			query:                model.MatchQuery{Address: "福井県小浜市山王前一丁目第22号", Category: model.CategoryParcel, Pref: "all", Limit: 1},
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "福井県小浜市山王前一丁目第２２号",
			wantUnmatchedAddress: nil,
			wantStructured:       map[string]any{FieldChome: nil, FieldKoaza: "一丁目第２２号"},
		},
		{
			// The address writes 番地, so the number is not the koaza 第２２号.
			// lg_code=182044 machiaza_id=0064001
			name:                 "issue502-6 [福井県小浜市山王前一丁目第22番地] number written with 番地",
			query:                query("福井県小浜市山王前一丁目第22番地"),
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "福井県小浜市山王前一丁目",
			wantUnmatchedAddress: []string{"第-22"},
			wantStructured:       map[string]any{FieldChome: "一丁目", FieldKoaza: nil},
		},
		{
			// lg_code=182044 machiaza_id=0064103
			name:                 "issue502-7 [福井県小浜市山王前一丁目第二十二号] number written in kanji",
			query:                query("福井県小浜市山王前一丁目第二十二号"),
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "福井県小浜市山王前一丁目第２２号",
			wantUnmatchedAddress: nil,
			wantStructured:       map[string]any{FieldChome: nil, FieldKoaza: "一丁目第２２号"},
		},
		{
			// lg_code=182044 machiaza_id=0064001
			name:                 "issue502-8 [福井県小浜市山王前一丁目第二十二番地] kanji number written with 番地",
			query:                query("福井県小浜市山王前一丁目第二十二番地"),
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "福井県小浜市山王前一丁目",
			wantUnmatchedAddress: []string{"第22番地"},
			wantStructured:       map[string]any{FieldChome: "一丁目", FieldKoaza: nil},
		},
	})
}
