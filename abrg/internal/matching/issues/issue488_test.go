package issues

import (
	"testing"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
)

// TestIssue488 covers residential addresses whose block number must not be read as a chome.
// Issue #488: 住居表示の街区符号が丁目として読まれ、別の丁目に照合される
// https://github.com/digital-go-jp/abr-geocoder/issues/488
func TestIssue488(t *testing.T) {
	query := func(address string) model.MatchQuery {
		return model.MatchQuery{Address: address, Category: model.CategoryAll, Pref: "all", Limit: 1}
	}

	runNormalizeTests(t, []normalizeTestCase{
		{
			// 湊新田 has a row without chome, which holds block 2 number 9,
			// and rows for 一丁目 and 二丁目.
			// lg_code=122033 machiaza_id=0074000
			name:                 "issue488-1 [千葉県市川市湊新田2番9号] block and number under the row without chome",
			query:                query("千葉県市川市湊新田2番9号"),
			wantMatchLevel:       model.MatchLevelResidentialDetail,
			wantMatchedAddress:   "千葉県市川市湊新田2-9",
			wantUnmatchedAddress: nil,
			wantStructured:       map[string]any{FieldOazaCho: "湊新田", FieldChome: nil, FieldBlkNum: "2", FieldRsdtNum: "9"},
		},
		{
			// lg_code=122033 machiaza_id=0074002
			name:                 "issue488-2 [千葉県市川市湊新田二丁目2番9号] chome written out",
			query:                query("千葉県市川市湊新田二丁目2番9号"),
			wantMatchLevel:       model.MatchLevelResidentialDetail,
			wantMatchedAddress:   "千葉県市川市湊新田二丁目2-9",
			wantUnmatchedAddress: nil,
			wantStructured:       map[string]any{FieldChome: "二丁目", FieldBlkNum: "2", FieldRsdtNum: "9"},
		},
		{
			// Written with hyphens, the first number is read as the chome.
			// lg_code=122033 machiaza_id=0074002
			name:                 "issue488-3 [千葉県市川市湊新田2-9-3] hyphens keep the chome reading",
			query:                query("千葉県市川市湊新田2-9-3"),
			wantMatchLevel:       model.MatchLevelResidentialDetail,
			wantMatchedAddress:   "千葉県市川市湊新田二丁目9-3",
			wantUnmatchedAddress: nil,
			wantStructured:       map[string]any{FieldChome: "二丁目", FieldBlkNum: "9", FieldRsdtNum: "3"},
		},
		{
			// Written with hyphens, the first number is read as the chome.
			// lg_code=122271 machiaza_id=0018002
			name:                 "issue488-4 [千葉県浦安市舞浜2-11] first number is the chome",
			query:                query("千葉県浦安市舞浜2-11"),
			wantMatchLevel:       model.MatchLevelResidentialBlock,
			wantMatchedAddress:   "千葉県浦安市舞浜２丁目11",
			wantUnmatchedAddress: nil,
			wantStructured:       map[string]any{FieldChome: "２丁目", FieldBlkNum: "11"},
		},
		{
			// The row without chome of 舞浜 holds no residence, so the first number is the chome
			// even when the address writes 番 and 号.
			// lg_code=122271 machiaza_id=0018002
			name:                 "issue488-5 [千葉県浦安市舞浜2番11号] row without chome holds no residence",
			query:                query("千葉県浦安市舞浜2番11号"),
			wantMatchLevel:       model.MatchLevelResidentialBlock,
			wantMatchedAddress:   "千葉県浦安市舞浜２丁目11",
			wantUnmatchedAddress: nil,
			wantStructured:       map[string]any{FieldChome: "２丁目", FieldBlkNum: "11"},
		},
		{
			// 深阪 writes its chome as N丁.
			// Block 1 number 1 exists under both 1丁 and 3丁.
			// lg_code=271420 machiaza_id=0004003
			name:                 "issue488-6 [大阪府堺市中区深阪3丁1-1] chome written as N丁",
			query:                query("大阪府堺市中区深阪3丁1-1"),
			wantMatchLevel:       model.MatchLevelResidentialDetail,
			wantMatchedAddress:   "大阪府堺市中区深阪３丁1-1",
			wantUnmatchedAddress: nil,
			wantStructured:       map[string]any{FieldChome: "３丁", FieldBlkNum: "1", FieldRsdtNum: "1"},
		},
		{
			// lg_code=271420 machiaza_id=0004003
			name:                 "issue488-7 [大阪府堺市中区深阪3丁1番1号] chome written as N丁 with 番 and 号",
			query:                query("大阪府堺市中区深阪3丁1番1号"),
			wantMatchLevel:       model.MatchLevelResidentialDetail,
			wantMatchedAddress:   "大阪府堺市中区深阪３丁1-1",
			wantUnmatchedAddress: nil,
			wantStructured:       map[string]any{FieldChome: "３丁", FieldBlkNum: "1", FieldRsdtNum: "1"},
		},
		{
			// 菅原通１丁 holds lots 10-3 and 3.
			// lg_code=271411 machiaza_id=0001001
			name:                 "issue488-8 [大阪府堺市堺区菅原通1丁10番地3] lot under a chome written as N丁",
			query:                query("大阪府堺市堺区菅原通1丁10番地3"),
			wantMatchLevel:       model.MatchLevelParcel,
			wantMatchedAddress:   "大阪府堺市堺区菅原通１丁10-3",
			wantUnmatchedAddress: nil,
			wantStructured:       map[string]any{FieldChome: "１丁", FieldPrcNum1: "10", FieldPrcNum2: "3"},
		},
		{
			// 浜崎通 has a row without chome, which holds the residences, and no chome 10.
			// lg_code=281051 machiaza_id=0032000
			name:                 "issue488-9 [兵庫県神戸市兵庫区浜崎通10番1号] block that names no chome",
			query:                query("兵庫県神戸市兵庫区浜崎通10番1号"),
			wantMatchLevel:       model.MatchLevelResidentialDetail,
			wantMatchedAddress:   "兵庫県神戸市兵庫区浜崎通10-1",
			wantUnmatchedAddress: nil,
			wantStructured:       map[string]any{FieldChome: nil, FieldBlkNum: "10", FieldRsdtNum: "1"},
		},
		{
			// The row without chome of 本町 holds block 1 with no residence numbers.
			// 本町１丁目 holds no residence.
			// lg_code=222101 machiaza_id=0119000
			name:                 "issue488-10 [静岡県富士市本町1番2号] block without the residence number",
			query:                query("静岡県富士市本町1番2号"),
			wantMatchLevel:       model.MatchLevelResidentialBlock,
			wantMatchedAddress:   "静岡県富士市本町1",
			wantUnmatchedAddress: []string{"-2"},
			wantStructured:       map[string]any{FieldChome: nil, FieldBlkNum: "1", FieldRsdtNum: nil},
		},
	})
}
