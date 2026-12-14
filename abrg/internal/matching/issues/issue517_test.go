package issues

import (
	"testing"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
)

// TestIssue517 covers the letter F written right after the lot number that follows a chome.
// The letter names a building like any other letter, so the number is looked up as the lot.
// Issue #517: 丁目の直後の番号に英字の F が後続する住所が、ABR に存在する番号に一致しない
// https://github.com/digital-go-jp/abr-geocoder/issues/517
func TestIssue517(t *testing.T) {
	query := func(address string) model.MatchQuery {
		return model.MatchQuery{Address: address, Category: model.CategoryAll, Pref: "all", Limit: 1}
	}

	runNormalizeTests(t, []normalizeTestCase{
		{
			name:                 "issue517-1 [大阪府松原市天美我堂１丁目７Ｆ棟２０７] parcel number before a building named F",
			query:                query("大阪府松原市天美我堂１丁目７Ｆ棟２０７"),
			wantMatchLevel:       model.MatchLevelParcel,
			wantMatchedAddress:   "大阪府松原市天美我堂１丁目7",
			wantUnmatchedAddress: []string{"F棟207"},
		},
		{
			name:                 "issue517-2 [大阪府松原市天美我堂１丁目７Ｆ１０４] parcel number before F and a room number",
			query:                query("大阪府松原市天美我堂１丁目７Ｆ１０４"),
			wantMatchLevel:       model.MatchLevelParcel,
			wantMatchedAddress:   "大阪府松原市天美我堂１丁目7",
			wantUnmatchedAddress: []string{"F104"},
		},
		{
			name:                 "issue517-3 [千葉県印西市舞姫２丁目２Ｆ棟７０４号室] parcel number before a building named F",
			query:                query("千葉県印西市舞姫２丁目２Ｆ棟７０４号室"),
			wantMatchLevel:       model.MatchLevelParcel,
			wantMatchedAddress:   "千葉県印西市舞姫二丁目2",
			wantUnmatchedAddress: []string{"F棟704号室"},
		},
		{
			name:                 "issue517-4 [兵庫県姫路市東延末１丁目２４Ｆビルハイツ１０２] parcel number before a building name starting with F",
			query:                query("兵庫県姫路市東延末１丁目２４Ｆビルハイツ１０２"),
			wantMatchLevel:       model.MatchLevelParcel,
			wantMatchedAddress:   "兵庫県姫路市東延末１丁目24",
			wantUnmatchedAddress: []string{"Fビルハイツ102"},
		},
		{
			name:                 "issue517-5 [神奈川県横浜市栄区笠間３丁目４５Ｆ４０４] block number before F and a room number",
			query:                query("神奈川県横浜市栄区笠間３丁目４５Ｆ４０４"),
			wantMatchLevel:       model.MatchLevelResidentialBlock,
			wantMatchedAddress:   "神奈川県横浜市栄区笠間三丁目45",
			wantUnmatchedAddress: []string{"F404"},
		},
		{
			name:                 "issue517-6 [北海道札幌市中央区南四条西５丁目８Ｆ４５ビル８Ｆ] number the chome has no lot for",
			query:                query("北海道札幌市中央区南四条西５丁目８Ｆ４５ビル８Ｆ"),
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "北海道札幌市中央区南４条西５丁目",
			wantUnmatchedAddress: []string{"8", "F45ビル8F"},
		},
		{
			name:                 "issue517-7 [東京都港区虎ノ門1丁目2階] number of a floor written with 階",
			query:                query("東京都港区虎ノ門1丁目2階"),
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "東京都港区虎ノ門１丁目",
			wantUnmatchedAddress: []string{"2階"},
		},
		{
			name:                 "issue517-8 [兵庫県神戸市西区池上１丁目１２番地の１Ｆ－２０７号] parcel number with a branch before a building named F",
			query:                query("兵庫県神戸市西区池上１丁目１２番地の１Ｆ－２０７号"),
			wantMatchLevel:       model.MatchLevelParcel,
			wantMatchedAddress:   "兵庫県神戸市西区池上１丁目12-1",
			wantUnmatchedAddress: []string{"F-207号"},
		},
		{
			name:                 "issue517-9 [兵庫県姫路市広畑区鶴町２丁目２５番地－１Ｆ] number with a branch the chome has no lot for",
			query:                query("兵庫県姫路市広畑区鶴町２丁目２５番地－１Ｆ"),
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "兵庫県姫路市広畑区鶴町２丁目",
			wantUnmatchedAddress: []string{"25-1", "F"},
		},
		{
			// A floor written with F right after a number is read as a lot when the chome has that lot.
			name:                 "issue517-10 [東京都港区虎ノ門1丁目3F山田ビル] block number before F and a name",
			query:                query("東京都港区虎ノ門1丁目3F山田ビル"),
			wantMatchLevel:       model.MatchLevelResidentialBlock,
			wantMatchedAddress:   "東京都港区虎ノ門１丁目3",
			wantUnmatchedAddress: []string{"F山田ビル"},
		},
	})
}
