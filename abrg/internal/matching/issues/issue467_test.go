package issues

import (
	"testing"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
)

// TestIssue467 covers towns whose name holds a numeral, 之, and a numeral.
// Issue #467: 漢数字 +「之」+ 漢数字 の文字列を含む町字（大字・小字）がマッチせず、match_level が city になるケースがある
// https://github.com/digital-go-jp/abr-geocoder/issues/467
func TestIssue467(t *testing.T) {
	query := func(address string, category model.Category) model.MatchQuery {
		return model.MatchQuery{Address: address, Category: category, Pref: "all", Limit: 1}
	}

	runNormalizeTests(t, []normalizeTestCase{
		{
			// lg_code=232351 machiaza_id=0039101
			name:                 "issue467-1 [愛知県弥富市五之三町伊三郎] town name alone",
			query:                query("愛知県弥富市五之三町伊三郎", model.CategoryBasic),
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "愛知県弥富市五之三町伊三郎",
			wantUnmatchedAddress: nil,
			wantStructured:       map[string]any{FieldOazaCho: "五之三町", FieldKoaza: "伊三郎"},
		},
		{
			name:                 "issue467-2 [愛知県弥富市五之三町伊三郎1番地] town name and a lot",
			query:                query("愛知県弥富市五之三町伊三郎1番地", model.CategoryAll),
			wantMatchLevel:       model.MatchLevelParcel,
			wantMatchedAddress:   "愛知県弥富市五之三町伊三郎1",
			wantUnmatchedAddress: nil,
			wantStructured:       map[string]any{FieldOazaCho: "五之三町", FieldKoaza: "伊三郎", FieldPrcNum1: "1"},
		},
		{
			// lg_code=232351 machiaza_id=0105000
			name:                 "issue467-4 [愛知県弥富市五の三] town name written with hiragana の",
			query:                query("愛知県弥富市五の三", model.CategoryAll),
			wantMatchLevel:       model.MatchLevelMachiaza,
			wantMatchedAddress:   "愛知県弥富市五之三",
			wantUnmatchedAddress: nil,
			wantStructured:       map[string]any{FieldOazaCho: "五之三"},
		},
		{
			// の between the numbers of a lot still joins them.
			name:                 "issue467-3 [三重県いなべ市北勢町飯倉467の3] lot number written with の",
			query:                query("三重県いなべ市北勢町飯倉467の3", model.CategoryAll),
			wantMatchLevel:       model.MatchLevelParcel,
			wantMatchedAddress:   "三重県いなべ市北勢町飯倉467-3",
			wantUnmatchedAddress: nil,
			wantStructured:       map[string]any{FieldPrcNum1: "467", FieldPrcNum2: "3"},
		},
		{
			// の after 号 joins a room number, and the residence before it is still found.
			name:                 "issue467-5 [埼玉県朝霞市北原１丁目２番地１８号の１０６] の after the residence number",
			query:                query("埼玉県朝霞市北原１丁目２番地１８号の１０６", model.CategoryAll),
			wantMatchLevel:       model.MatchLevelResidentialDetail,
			wantMatchedAddress:   "埼玉県朝霞市北原１丁目2-18",
			wantUnmatchedAddress: []string{"-106"},
			wantStructured:       map[string]any{FieldBlkNum: "2", FieldRsdtNum: "18"},
		},
	})
}
