package issues

import (
	"testing"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
)

// TestIssue470 covers machiaza names ABR writes with full-width digits and symbols.
// The output keeps the ABR notation, while the input may write the digits in any form.
// Lot numbers are half-width in ABR and stay so.
// Issue #470: 町字名の全角英数字が半角になり、abrg の出力が ABR の表記と異なる
// https://github.com/digital-go-jp/abr-geocoder/issues/470
func TestIssue470(t *testing.T) {
	query := func(address string) model.MatchQuery {
		return model.MatchQuery{Address: address, Category: model.CategoryAll, Pref: "all", Limit: 1}
	}

	runNormalizeTests(t, []normalizeTestCase{
		{
			// lg_code=011011 machiaza_id=0013002
			name:                 "issue470-1 [北海道札幌市中央区北一条西二丁目1] oaza_cho and chome",
			query:                query("北海道札幌市中央区北一条西二丁目1"),
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "北海道札幌市中央区北１条西２丁目",
			wantUnmatchedAddress: []string{"1"},
			wantStructured:       map[string]any{FieldOazaCho: "北１条西", FieldChome: "２丁目"},
		},
		{
			// lg_code=032026 machiaza_id=0008135
			name:                 "issue470-2 [岩手県宮古市小国第5地割] koaza",
			query:                query("岩手県宮古市小国第5地割"),
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "岩手県宮古市小国第５地割",
			wantUnmatchedAddress: nil,
			wantStructured:       map[string]any{FieldOazaCho: "小国", FieldKoaza: "第５地割"},
		},
		{
			// lg_code=184047 machiaza_id=0009170
			name:                 "issue470-3 [福井県南条郡南越前町上野50字] koaza",
			query:                query("福井県南条郡南越前町上野50字"),
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "福井県南条郡南越前町上野５０字",
			wantUnmatchedAddress: nil,
			wantStructured:       map[string]any{FieldOazaCho: "上野", FieldKoaza: "５０字"},
		},
		{
			// lg_code=122203 machiaza_id=0039002 holds parcel 926-3.
			name:                 "issue470-4 [千葉県流山市西初石２丁目９２６番３] parcel under a full-width chome",
			query:                query("千葉県流山市西初石２丁目９２６番３"),
			wantMatchLevel:       model.MatchLevelParcel,
			wantMatchedAddress:   "千葉県流山市西初石２丁目926-3",
			wantUnmatchedAddress: nil,
			wantStructured:       map[string]any{FieldChome: "２丁目", FieldPrcNum1: "926", FieldPrcNum2: "3"},
		},
		{
			// lg_code=242101 machiaza_id=0144000
			name:                 "issue470-5 [三重県亀山市萩＿] full-width symbol",
			query:                query("三重県亀山市萩＿"),
			wantMatchLevel:       model.MatchLevelMachiaza,
			wantMatchedAddress:   "三重県亀山市大字萩＿",
			wantUnmatchedAddress: nil,
			wantStructured:       map[string]any{FieldOazaCho: "大字萩＿"},
		},
		{
			// lg_code=122271 has 舞浜 without a chome (machiaza_id=0018000) and 舞浜２丁目 (machiaza_id=0018002).
			// The hyphen form reaches the block through the row without a chome.
			name:                 "issue470-6 [千葉県浦安市舞浜2-11] chome read from the hyphen form",
			query:                query("千葉県浦安市舞浜2-11"),
			wantMatchLevel:       model.MatchLevelResidentialBlock,
			wantMatchedAddress:   "千葉県浦安市舞浜２丁目11",
			wantUnmatchedAddress: nil,
			wantStructured:       map[string]any{FieldChome: "２丁目", FieldBlkNum: "11"},
		},
		{
			// lg_code=032026 machiaza_id=0032002 is 小山田二丁目.
			name:                 "issue470-7 [岩手県宮古市小山田2-1] kanji chome read from the hyphen form",
			query:                query("岩手県宮古市小山田2-1"),
			wantMatchLevel:       model.MatchLevelResidentialBlock,
			wantMatchedAddress:   "岩手県宮古市小山田二丁目1",
			wantUnmatchedAddress: nil,
			wantStructured:       map[string]any{FieldChome: "二丁目", FieldBlkNum: "1"},
		},
		{
			// lg_code=271420 machiaza_id=0004003 is 深阪３丁, a chome ABR writes without 目.
			name:                 "issue470-8 [大阪府堺市中区深阪3-1-1] chome written 丁 read from the hyphen form",
			query:                query("大阪府堺市中区深阪3-1-1"),
			wantMatchLevel:       model.MatchLevelResidentialDetail,
			wantMatchedAddress:   "大阪府堺市中区深阪３丁1-1",
			wantUnmatchedAddress: nil,
			wantStructured:       map[string]any{FieldChome: "３丁", FieldBlkNum: "1", FieldRsdtNum: "1"},
		},
	})
}
