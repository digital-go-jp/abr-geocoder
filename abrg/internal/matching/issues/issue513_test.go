package issues

import (
	"testing"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
)

// TestIssue513 covers a hyphen written right after a chome, or right after the lot number that follows it, before a building name.
// Issue #513: 丁目または番号の直後にハイフンがある住所が、丁目と番号に一致しない
// https://github.com/digital-go-jp/abr-geocoder/issues/513
func TestIssue513(t *testing.T) {
	query := func(address string) model.MatchQuery {
		return model.MatchQuery{Address: address, Category: model.CategoryAll, Pref: "all", Limit: 1}
	}

	runNormalizeTests(t, []normalizeTestCase{
		{
			name:                 "issue513-1 [埼玉県狭山市入間川３丁目－２番－１７号パレストーホー２０２] hyphen after chome",
			query:                query("埼玉県狭山市入間川３丁目－２番－１７号パレストーホー２０２"),
			wantMatchLevel:       model.MatchLevelResidentialDetail,
			wantMatchedAddress:   "埼玉県狭山市入間川３丁目2-17",
			wantUnmatchedAddress: []string{"パレストーホー202"},
		},
		{
			name:                 "issue513-2 [三重県四日市市堀木１丁目‐２番‐６‐２０８号サニータウン堀木] hyphen after chome before a number written with 号",
			query:                query("三重県四日市市堀木１丁目‐２番‐６‐２０８号サニータウン堀木"),
			wantMatchLevel:       model.MatchLevelResidentialDetail,
			wantMatchedAddress:   "三重県四日市市堀木一丁目2-6",
			wantUnmatchedAddress: []string{"-208", "サニータウン堀木"},
		},
		{
			name:                 "issue513-3 [神奈川県横須賀市若松町３丁目１６－サンコリーヌタワー５０５] hyphen after a number the chome has no lot for",
			query:                query("神奈川県横須賀市若松町３丁目１６－サンコリーヌタワー５０５"),
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "神奈川県横須賀市若松町３丁目",
			wantUnmatchedAddress: []string{"16", "サンコリーヌタワー505"},
		},
		{
			name:                 "issue513-4 [埼玉県三郷市鷹野１丁目２５５－ガーデンヒルズ２０５] hyphen after a parcel number",
			query:                query("埼玉県三郷市鷹野１丁目２５５－ガーデンヒルズ２０５"),
			wantMatchLevel:       model.MatchLevelParcel,
			wantMatchedAddress:   "埼玉県三郷市鷹野１丁目255",
			wantUnmatchedAddress: []string{"ガーデンヒルズ205"},
		},
		{
			name:                 "issue513-5 [大阪府大阪市東淀川区豊新１丁目２０－Ｂ豊里コーポＢ３０４房] hyphen after a block number before a latin letter",
			query:                query("大阪府大阪市東淀川区豊新１丁目２０－Ｂ豊里コーポＢ３０４房"),
			wantMatchLevel:       model.MatchLevelResidentialBlock,
			wantMatchedAddress:   "大阪府大阪市東淀川区豊新１丁目20",
			wantUnmatchedAddress: []string{"B豊里コーポB304房"},
		},
		{
			name:                 "issue513-6 [大阪府八尾市北木の本４丁目２０－そ] hyphen after a parcel number before a kana",
			query:                query("大阪府八尾市北木の本４丁目２０－そ"),
			wantMatchLevel:       model.MatchLevelParcel,
			wantMatchedAddress:   "大阪府八尾市北木の本４丁目20",
			wantUnmatchedAddress: []string{"そ"},
		},
		{
			name:                 "issue513-7 [東京都中野区大和町３丁目－１１番－８号ベネチアーノ－３０７] hyphen after chome and inside the building name",
			query:                query("東京都中野区大和町３丁目－１１番－８号ベネチアーノ－３０７"),
			wantMatchLevel:       model.MatchLevelResidentialDetail,
			wantMatchedAddress:   "東京都中野区大和町３丁目11-8",
			wantUnmatchedAddress: []string{"ベネチアーノ-307"},
		},
		{
			name:                 "issue513-8 [千葉県千葉市稲毛区稲毛町５丁目４４９－Ｂ１０３号] hyphen after a number the chome has no lot for, before a room number",
			query:                query("千葉県千葉市稲毛区稲毛町５丁目４４９－Ｂ１０３号"),
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "千葉県千葉市稲毛区稲毛町５丁目",
			wantUnmatchedAddress: []string{"449", "B103号"},
		},
	})
}
