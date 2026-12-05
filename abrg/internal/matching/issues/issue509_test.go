package issues

import (
	"testing"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
)

// TestIssue509 covers the notation of the unmatched part, which keeps the characters of the input.
// Issue #509: 丁目の後ろが「文字＋数字＋号」で終わる住所で、unmatched_address に入力に無いハイフンが出る
// https://github.com/digital-go-jp/abr-geocoder/issues/509
func TestIssue509(t *testing.T) {
	query := func(address string) model.MatchQuery {
		return model.MatchQuery{Address: address, Category: model.CategoryAll, Pref: "all", Limit: 1}
	}

	runNormalizeTests(t, []normalizeTestCase{
		{
			// 京都市上京区 has no town of this name, and the building name keeps its long vowel mark.
			name:                 "issue509-1 [京都府京都市上京区河原町荒神口西北角レインボービル３階] long vowel mark in a building name",
			query:                query("京都府京都市上京区河原町荒神口西北角レインボービル３階"),
			wantMatchLevel:       model.MatchLevelCity,
			wantMatchedAddress:   "京都府京都市上京区",
			wantUnmatchedAddress: []string{"河原町荒神口西北角レインボービル3階"},
		},
		{
			// The long vowel mark between the digits stands for a hyphen, and the one in the building name is kept.
			name:                 "issue509-2 [京都府京都市上京区河原町荒神口１ー２レインボービル] long vowel mark as a hyphen and in a building name",
			query:                query("京都府京都市上京区河原町荒神口１ー２レインボービル"),
			wantMatchLevel:       model.MatchLevelCity,
			wantMatchedAddress:   "京都府京都市上京区",
			wantUnmatchedAddress: []string{"河原町荒神口1-2", "レインボービル"},
		},
		{
			// lg_code=261076 machiaza_id=0184000
			name:                 "issue509-3 [京都府京都市南区大黒町２９０ｏｆｆｉｃｅバニスター京都] town matched without the lot number",
			query:                query("京都府京都市南区大黒町２９０ｏｆｆｉｃｅバニスター京都"),
			wantMatchLevel:       model.MatchLevelMachiaza,
			wantMatchedAddress:   "京都府京都市南区大黒町",
			wantUnmatchedAddress: []string{"290officeバニスター京都"},
		},
	})
}
