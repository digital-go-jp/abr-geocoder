package issues

import (
	"testing"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
)

// TestIssue536 covers a town whose chome is written with 丁 and no 目.
// A chome that the input writes as 丁目 is matched, so it stays out of unmatched_address.
// lg_code=271411 machiaza_id=0001001 is 菅原通１丁 in 堺市堺区.
// lg_code=271454 machiaza_id=0017001 is 竹城台一丁 in 堺市南区, and
// machiaza_id=0017002 is 竹城台２丁.
// Issue #536: 「丁」で終わる町字に一致した住所で、一致した丁目が unmatched_address に重複して出る
// https://github.com/digital-go-jp/abr-geocoder/issues/536
func TestIssue536(t *testing.T) {
	testCase := func(name, address, wantMatched string, wantUnmatched ...string) normalizeTestCase {
		return normalizeTestCase{
			name:                 "issue536 [" + address + "] " + name,
			query:                model.MatchQuery{Address: address, Category: model.CategoryBasic, Pref: "all", Limit: 1},
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   wantMatched,
			wantUnmatchedAddress: wantUnmatched,
		}
	}

	runNormalizeTests(t, []normalizeTestCase{
		testCase("chome written as 丁目", "大阪府堺市堺区菅原通1丁目2", "大阪府堺市堺区菅原通１丁", "2"),
		testCase("chome written as 丁目", "大阪府堺市堺区菅原通1丁目2番地", "大阪府堺市堺区菅原通１丁", "2"),
		testCase("chome written in kanji", "大阪府堺市堺区菅原通一丁目2", "大阪府堺市堺区菅原通１丁", "2"),
		testCase("town with a kanji chome", "大阪府堺市南区竹城台1丁目2", "大阪府堺市南区竹城台一丁", "2"),
		testCase("second chome", "大阪府堺市南区竹城台2丁目3", "大阪府堺市南区竹城台２丁", "3"),
		testCase("building after the number", "大阪府堺市南区竹城台1丁目2番2棟", "大阪府堺市南区竹城台一丁", "2", "2棟"),
		testCase("chome written as 丁", "大阪府堺市堺区菅原通1丁2", "大阪府堺市堺区菅原通１丁", "2"),
		testCase("chome not written", "大阪府堺市堺区菅原通1-2", "大阪府堺市堺区菅原通１丁", "2"),
		testCase("two numbers", "大阪府堺市堺区菅原通1丁目2-3", "大阪府堺市堺区菅原通１丁", "2-3"),
	})
}
