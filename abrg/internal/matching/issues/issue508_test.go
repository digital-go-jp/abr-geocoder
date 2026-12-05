package issues

import (
	"testing"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
)

// TestIssue508 covers a lot number that follows a chome written in arabic numerals
// and runs into a building name without a separator.
// Issue #508: 丁目の後ろに文字が続く住所が、ABR にある丁目に一致せず市区町村か大字で止まる
// https://github.com/digital-go-jp/abr-geocoder/issues/508
func TestIssue508(t *testing.T) {
	query := func(address string) model.MatchQuery {
		return model.MatchQuery{Address: address, Category: model.CategoryAll, Pref: "all", Limit: 1}
	}

	runNormalizeTests(t, []normalizeTestCase{
		{
			// lg_code=242021 machiaza_id=0116003
			name:                 "issue508-1 [三重県四日市市笹川３丁目２３５エクセル笹川２０８] building name with katakana",
			query:                query("三重県四日市市笹川３丁目２３５エクセル笹川２０８"),
			wantMatchLevel:       model.MatchLevelParcel,
			wantMatchedAddress:   "三重県四日市市笹川三丁目235",
			wantUnmatchedAddress: []string{"エクセル笹川208"},
			wantStructured:       map[string]any{FieldChome: "三丁目", FieldPrcNum1: "235"},
		},
		{
			name:                 "issue508-2 [三重県四日市市笹川三丁目２３５エクセル笹川２０８] chome in kanji numerals",
			query:                query("三重県四日市市笹川三丁目２３５エクセル笹川２０８"),
			wantMatchLevel:       model.MatchLevelParcel,
			wantMatchedAddress:   "三重県四日市市笹川三丁目235",
			wantUnmatchedAddress: []string{"エクセル笹川208"},
			wantStructured:       map[string]any{FieldChome: "三丁目", FieldPrcNum1: "235"},
		},
		{
			name:                 "issue508-3 [兵庫県姫路市東延末４丁目６０クリーンアートビル] building name with a long vowel mark",
			query:                query("兵庫県姫路市東延末４丁目６０クリーンアートビル"),
			wantMatchLevel:       model.MatchLevelParcel,
			wantMatchedAddress:   "兵庫県姫路市東延末４丁目60",
			wantUnmatchedAddress: []string{"クリーンアートビル"},
			wantStructured:       map[string]any{FieldChome: "４丁目", FieldPrcNum1: "60"},
		},
		{
			// 塩浜本町一丁目 has no lot or block numbered 1, and the building name stays in the unmatched part.
			// lg_code=242021 machiaza_id=0121001
			name:                 "issue508-4 [三重県四日市市塩浜本町１丁目１塩浜地区市民センター内] building name in kanji",
			query:                query("三重県四日市市塩浜本町１丁目１塩浜地区市民センター内"),
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "三重県四日市市塩浜本町一丁目",
			wantUnmatchedAddress: []string{"1", "塩浜地区市民センター内"},
			wantStructured:       map[string]any{FieldChome: "一丁目"},
		},
		{
			name:                 "issue508-5 [東京都港区虎ノ門1丁目1親和ビル内] block number of a residential address",
			query:                query("東京都港区虎ノ門1丁目1親和ビル内"),
			wantMatchLevel:       model.MatchLevelResidentialBlock,
			wantMatchedAddress:   "東京都港区虎ノ門１丁目1",
			wantUnmatchedAddress: []string{"親和ビル内"},
			wantStructured:       map[string]any{FieldChome: "１丁目"},
		},
	})
}
