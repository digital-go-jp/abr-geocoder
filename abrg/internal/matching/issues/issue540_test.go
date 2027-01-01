package issues

import (
	"testing"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
)

// TestIssue540 covers の before a room or floor number that follows N番M号 or N-M.
// lg_code=231045 machiaza_id=0056002 is 那古野二丁目 in 名古屋市西区.
// Issue #540: 「N番M号」の後ろに「室」「のP号室」が続く住所で、unmatched_address の「号室」が数字から離れる
// https://github.com/digital-go-jp/abr-geocoder/issues/540
func TestIssue540(t *testing.T) {
	testCase := func(address string, wantUnmatched ...string) normalizeTestCase {
		return normalizeTestCase{
			name:                 "issue540 [" + address + "]",
			query:                model.MatchQuery{Address: address, Category: model.CategoryResidential, Pref: "all", Limit: 1},
			wantMatchLevel:       model.MatchLevelResidentialDetail,
			wantMatchedAddress:   "愛知県名古屋市西区那古野二丁目23-21",
			wantUnmatchedAddress: wantUnmatched,
		}
	}

	runNormalizeTests(t, []normalizeTestCase{
		testCase("愛知県名古屋市西区那古野２丁目２３番２１号の３０１号室", "301号室"),
		testCase("愛知県名古屋市西区那古野２丁目２３番２１号の２階", "2階"),
		testCase("愛知県名古屋市西区那古野２丁目２３番２１号の２Ｆ", "2F"),
		testCase("愛知県名古屋市西区那古野２丁目２３－２１の２Ｆ", "2F"),
	})
}
