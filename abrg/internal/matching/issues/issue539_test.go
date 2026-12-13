package issues

import (
	"testing"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
)

// TestIssue539 covers a koaza named by a number and written N部 or Nの部.
// ABR names it by the number alone, "弐部" or "７２字" depending on the town.
// lg_code=173860 machiaza_id=0008127 is 小川弐 in 宝達志水町.
// Issue #539: 小字を「数字＋の部」で書き番地が続く住所で、別の小字に一致する
// https://github.com/digital-go-jp/abr-geocoder/issues/539
func TestIssue539(t *testing.T) {
	testCase := func(address string, level model.MatchLevel, wantMatched string, wantUnmatched ...string) normalizeTestCase {
		return normalizeTestCase{
			name:                 "issue539 [" + address + "]",
			query:                model.MatchQuery{Address: address, Category: model.CategoryAll, Pref: "all", Limit: 1},
			wantMatchLevel:       level,
			wantMatchedAddress:   wantMatched,
			wantUnmatchedAddress: wantUnmatched,
		}
	}
	runNormalizeTests(t, []normalizeTestCase{
		// ABR names the koaza by the number alone.
		testCase("石川県羽咋郡宝達志水町小川２の部７５番地１", model.MatchLevelParcel, "石川県羽咋郡宝達志水町小川弐75-1"),
		testCase("石川県羽咋郡宝達志水町小川弐の部７５番地１", model.MatchLevelParcel, "石川県羽咋郡宝達志水町小川弐75-1"),
		testCase("石川県羽咋郡宝達志水町小川弐部７５番地１", model.MatchLevelParcel, "石川県羽咋郡宝達志水町小川弐75-1"),
		testCase("石川県羽咋郡志賀町阿川七部１４６番地", model.MatchLevelParcel, "石川県羽咋郡志賀町阿川七146"),
		testCase("石川県鹿島郡中能登町井田４２部１４番地１", model.MatchLevelParcel, "石川県鹿島郡中能登町井田四弐14-1"),
		testCase("石川県羽咋郡宝達志水町小川２の部１", model.MatchLevelParcel, "石川県羽咋郡宝達志水町小川弐1"),
		testCase("石川県七尾市大田町百二部１番地", model.MatchLevelParcel, "石川県七尾市大田町１０２-1"),
		// ABR names the koaza N部 or N字.
		testCase("石川県珠洲市飯田町２の部５番地", model.MatchLevelMachiazaDetail, "石川県珠洲市飯田町弐部", "5"),
		testCase("石川県羽咋市柳田町七弐部７１番地", model.MatchLevelMachiazaDetail, "石川県羽咋市柳田町７２字", "71"),
		testCase("石川県金沢市田上本町６の部１番地", model.MatchLevelMachiazaDetail, "石川県金沢市田上本町六字", "1"),
		// ABR has the koaza under both N部 and N字, with the lots under N字.
		testCase("石川県珠洲市上戸町北方２の部３番地", model.MatchLevelParcel, "石川県珠洲市上戸町北方弐字3"),
		// ABR puts a prefix before the number.
		testCase("石川県珠洲市唐笠町八ケ山２の部５番地", model.MatchLevelParcel, "石川県珠洲市唐笠町八ケ山弐部5"),
		testCase("石川県珠洲市上戸町南方元見付村大字春日野５の部１番地", model.MatchLevelParcel, "石川県珠洲市上戸町南方元見付村大字春日野五字1"),
		// N部 and N号 after the lot number are not a koaza.
		testCase("石川県七尾市中島町横見壱１６番地－１部１号室", model.MatchLevelParcel, "石川県七尾市中島町横見壱16-1", "部1号室"),
		testCase("石川県珠洲市上戸町北方弐字４番地－１－Ａ２号５", model.MatchLevelParcel, "石川県珠洲市上戸町北方弐字4-1", "A2号5"),
	})
}
