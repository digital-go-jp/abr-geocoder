package issues

import (
	"testing"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
)

// TestNumberedKoaza covers a koaza named by a number.
// ABR records it as "２３字", "第９号" or "９号" depending on the town,
// and an address may write any of the three.
func TestNumberedKoaza(t *testing.T) {
	runNormalizeTests(t, []normalizeTestCase{
		{
			name: "[福井県あわら市下番第２３号２番地１４] 第N号 for N字",
			query: model.MatchQuery{
				Address:  "福井県あわら市下番第２３号２番地１４",
				Category: model.CategoryAll,
				Limit:    1,
			},
			wantMatchLevel:     model.MatchLevelParcel,
			wantMatchedAddress: "福井県あわら市下番２３字2-14",
		},
		{
			name: "[福井県あわら市中番９号１番地] N号 for N字",
			query: model.MatchQuery{
				Address:  "福井県あわら市中番９号１番地",
				Category: model.CategoryAll,
				Limit:    1,
			},
			wantMatchLevel:     model.MatchLevelParcel,
			wantMatchedAddress: "福井県あわら市中番９字1",
		},
		{
			name: "[福井県小浜市湊９号２２番地] N号 for 第N号",
			query: model.MatchQuery{
				Address:  "福井県小浜市湊９号２２番地",
				Category: model.CategoryAll,
				Limit:    1,
			},
			wantMatchLevel:     model.MatchLevelParcel,
			wantMatchedAddress: "福井県小浜市湊第９号22",
		},
		{
			name: "[福井県福井市山内町第２号７番地] lot number absent from ABR",
			query: model.MatchQuery{
				Address:  "福井県福井市山内町第２号７番地",
				Category: model.CategoryAll,
				Limit:    1,
			},
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "福井県福井市山内町２字",
			wantUnmatchedAddress: []string{"7"},
		},
	})
}
