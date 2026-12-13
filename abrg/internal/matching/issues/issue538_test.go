package issues

import (
	"testing"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
)

// TestIssue538 covers N番地M号 followed by a building name or a room number.
// The address matches as the same address written N番M号 does.
// lg_code=231045 machiaza_id=0056002 is 那古野二丁目 in 名古屋市西区.
// lg_code=152102 machiaza_id=0276000 is 新座甲 in 十日町市, which has no residential addressing.
// Issue #538: 「N番地M号」の後ろに建物名が続く住所で、住居番号に一致しない
// https://github.com/digital-go-jp/abr-geocoder/issues/538
func TestIssue538(t *testing.T) {
	testCase := func(address string, level model.MatchLevel, wantMatched string, wantUnmatched ...string) normalizeTestCase {
		return normalizeTestCase{
			name:                 "issue538 [" + address + "]",
			query:                model.MatchQuery{Address: address, Category: model.CategoryAll, Pref: "all", Limit: 1},
			wantMatchLevel:       level,
			wantMatchedAddress:   wantMatched,
			wantUnmatchedAddress: wantUnmatched,
		}
	}
	const nagono = "愛知県名古屋市西区那古野二丁目23-21"

	runNormalizeTests(t, []normalizeTestCase{
		testCase("愛知県名古屋市西区那古野２丁目２３番地２１号名駅ビル", model.MatchLevelResidentialDetail, nagono, "名駅ビル"),
		testCase("愛知県名古屋市西区那古野２丁目２３番地２１号なごのビル", model.MatchLevelResidentialDetail, nagono, "なごのビル"),
		testCase("愛知県名古屋市西区那古野２丁目２３番地２１号ABCビル", model.MatchLevelResidentialDetail, nagono, "ABCビル"),
		testCase("愛知県名古屋市西区那古野２丁目２３番地２１号３０１", model.MatchLevelResidentialDetail, nagono, "301"),
		testCase("愛知県名古屋市西区那古野２丁目２３番地２１号Ａ棟", model.MatchLevelResidentialDetail, nagono, "A棟"),
		testCase("愛知県名古屋市西区那古野２丁目２３番地２１号ｄｅｒａ－ｄｏ：ｌａ名駅２ｋ", model.MatchLevelResidentialDetail, nagono, "dera-do:la名駅2k"),
		testCase("東京都中央区銀座１丁目２２番地１１号銀座大竹ビル", model.MatchLevelResidentialDetail, "東京都中央区銀座１丁目22-11", "銀座大竹ビル"),
		testCase("新潟県十日町市新座甲６２０番地５号２階", model.MatchLevelMachiaza, "新潟県十日町市新座甲", "620-5", "2階"),
		testCase("新潟県十日町市新座甲６２０番地５号新座ビル", model.MatchLevelMachiaza, "新潟県十日町市新座甲", "620-5", "新座ビル"),
		// Nothing follows 号.
		testCase("愛知県名古屋市西区那古野２丁目２３番地２１号", model.MatchLevelResidentialDetail, nagono),
	})
}
