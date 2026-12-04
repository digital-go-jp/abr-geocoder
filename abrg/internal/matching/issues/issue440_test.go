package issues

import (
	"testing"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
)

// TestIssue440 covers Kyoto addresses whose streets and town ABR does not record as a pair.
// Such an address stops at the ward when the fuzzy search would answer a town it does not name.
// Issue #440: 京都市通り名地域の入力住所が別の場所を示すと思われる住所に変換されて出力される
// https://github.com/digital-go-jp/abr-geocoder/issues/440
func TestIssue440(t *testing.T) {
	query := func(address string) model.MatchQuery {
		return model.MatchQuery{Address: address, Category: model.CategoryAll, Pref: "all", Limit: 1}
	}

	runNormalizeTests(t, []normalizeTestCase{
		{
			// ABR records 一観音町 under 七本松通一条上る and other streets, not under 七本松通中立売上る.
			// It records 三軒町 under that street, which the address does not name.
			// lg_code=261025 machiaza_id=0017000
			name:                 "issue440-1 [京都府京都市上京区七本松通中立売上る一観音町４２８番地] town under streets ABR does not pair it with",
			query:                query("京都府京都市上京区七本松通中立売上る一観音町４２８番地"),
			wantMatchLevel:       model.MatchLevelCity,
			wantMatchedAddress:   "京都府京都市上京区",
			wantUnmatchedAddress: []string{"七本松通中立売上る一観音町428"},
			wantStructured:       map[string]any{FieldOazaCho: nil, FieldKyotoSt: nil},
		},
		{
			// lg_code=261025 machiaza_id=0253000
			name:                 "issue440-2 [京都府京都市上京区七本松通一条西入新建町１０番地の１] lot with a branch number",
			query:                query("京都府京都市上京区七本松通一条西入新建町１０番地の１"),
			wantMatchLevel:       model.MatchLevelCity,
			wantMatchedAddress:   "京都府京都市上京区",
			wantUnmatchedAddress: []string{"七本松通一条西入新建町10-1"},
			wantStructured:       map[string]any{FieldOazaCho: nil, FieldKyotoSt: nil},
		},
		{
			name:                 "issue440-3 [京都府京都市上京区寺之内通堀川西入上天神町] town alone",
			query:                query("京都府京都市上京区寺之内通堀川西入上天神町"),
			wantMatchLevel:       model.MatchLevelCity,
			wantMatchedAddress:   "京都府京都市上京区",
			wantUnmatchedAddress: []string{"寺之内通堀川西入上天神町"},
			wantStructured:       map[string]any{FieldOazaCho: nil, FieldKyotoSt: nil},
		},
		{
			// ABR records this pair, so the address matches as written.
			// lg_code=261025 machiaza_id=0093104
			name:                 "issue440-4 [京都府京都市上京区堀川通寺之内上る上天神町] pair that ABR records",
			query:                query("京都府京都市上京区堀川通寺之内上る上天神町"),
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "京都府京都市上京区堀川通寺之内上る上天神町",
			wantUnmatchedAddress: nil,
			wantStructured:       map[string]any{FieldOazaCho: "上天神町", FieldKyotoSt: "堀川通寺之内上る"},
		},
		{
			// 上京区 has four towns named 亀屋町, which only the streets tell apart.
			// ABR records none of them under 烏丸通今出川上る, so the answer of the fuzzy search stays.
			name:                 "issue440-5 [京都府京都市上京区烏丸通今出川上る亀屋町] town name shared by several towns",
			query:                query("京都府京都市上京区烏丸通今出川上る亀屋町"),
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "京都府京都市上京区烏丸通今出川上る岡松町",
			wantUnmatchedAddress: nil,
			wantStructured:       map[string]any{FieldOazaCho: "岡松町", FieldKyotoSt: "烏丸通今出川上る"},
		},
		{
			// The town name holds a numeral, and the street ends with 二丁目.
			name:                 "issue440-6 [京都府京都市上京区今出川通七本松西入二丁目三軒町] numeral in the town after 丁目",
			query:                query("京都府京都市上京区今出川通七本松西入二丁目三軒町"),
			wantMatchLevel:       model.MatchLevelCity,
			wantMatchedAddress:   "京都府京都市上京区",
			wantUnmatchedAddress: []string{"今出川通七本松西入二丁目三軒町"},
			wantStructured:       map[string]any{FieldOazaCho: nil, FieldKyotoSt: nil},
		},
	})
}
