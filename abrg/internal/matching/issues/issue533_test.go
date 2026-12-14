package issues

import (
	"testing"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
)

// TestIssue533 covers a number equal to the chome written before it, in an
// address whose town is found by the fuzzy search.
// The number is a block or lot number and stays in unmatched_address.
// lg_code=102016 machiaza_id=0030001 is 大手町一丁目 in 前橋市, and
// machiaza_id=0030002 is 大手町二丁目.
// Issue #533: fuzzy 検索で一致した住所で、丁目の数字と等しい番号が unmatched_address から消える
// https://github.com/digital-go-jp/abr-geocoder/issues/533
func TestIssue533(t *testing.T) {
	testCase := func(name, address, wantMatched string, wantUnmatched ...string) normalizeTestCase {
		return normalizeTestCase{
			name:                 "issue533 [" + address + "] " + name,
			query:                model.MatchQuery{Address: address, Category: model.CategoryBasic, Pref: "all", Limit: 1},
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   wantMatched,
			wantUnmatchedAddress: wantUnmatched,
		}
	}

	runNormalizeTests(t, []normalizeTestCase{
		testCase("block number equal to the chome", "前檎市大手町1丁目1-1", "群馬県前橋市大手町一丁目", "1-1"),
		testCase("block number equal to the chome", "前檎市大手町1丁目1-2", "群馬県前橋市大手町一丁目", "1-2"),
		testCase("block number equal to the chome", "前檎市大手町1丁目1-11", "群馬県前橋市大手町一丁目", "1-11"),
		testCase("block number equal to the chome", "前檎市大手町2丁目2-5", "群馬県前橋市大手町二丁目", "2-5"),
		testCase("single number equal to the chome", "前檎市大手町1丁目1", "群馬県前橋市大手町一丁目", "1"),
		testCase("town misspelled", "前橋市大手街1丁目1-1", "群馬県前橋市大手町一丁目", "1-1"),
		testCase("block number different from the chome", "前檎市大手町1丁目2-1", "群馬県前橋市大手町一丁目", "2-1"),
		// With no chome written, the leading number names the chome.
		testCase("chome not written", "前檎市大手町1-1-1", "群馬県前橋市大手町一丁目", "1-1"),
	})
}
