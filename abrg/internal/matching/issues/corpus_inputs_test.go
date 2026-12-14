package issues

import (
	"testing"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
)

// TestCorpusInputs pins real corporate addresses that take paths no other
// regression case reaches.
func TestCorpusInputs(t *testing.T) {
	query := func(address string, category model.Category) model.MatchQuery {
		return model.MatchQuery{Address: address, Category: category, Pref: "all", Limit: 1}
	}
	tests := []normalizeTestCase{
		{
			// A hyphen right after 丁目 opens the lot number, and the building
			// name after it stays unmatched.
			// lg_code=011011 machiaza_id=0064003 is 南3条東3丁目.
			name:                 "chome followed by hyphen and building",
			query:                query("北海道札幌市中央区南三条東３丁目－８ラフィネタワー２１０２", model.CategoryAll),
			wantMatchLevel:       model.MatchLevelParcel,
			wantMatchedAddress:   "北海道札幌市中央区南３条東３丁目8",
			wantUnmatchedAddress: []string{"ラフィネタワー2102"},
		},
		{
			// The number before a trailing hyphen is the 丁目.
			// lg_code=122271 machiaza_id=0018002 is 舞浜2丁目.
			name:               "trailing hyphen after chome number",
			query:              query("千葉県浦安市舞浜2-", model.CategoryAll),
			wantMatchLevel:     model.MatchLevelMachiazaDetail,
			wantMatchedAddress: "千葉県浦安市舞浜２丁目",
		},
		{
			// The town is looked up under the city corrected from ●木市.
			// lg_code=272116 machiaza_id=0128000 is 中津町 in 茨木市.
			name:                 "town under corrected city",
			query:                query("大阪府●木市中津町５番２号の３", model.CategoryAll),
			wantMatchLevel:       model.MatchLevelMachiaza,
			wantMatchedAddress:   "大阪府茨木市中津町",
			wantUnmatchedAddress: []string{"5-2-3"},
		},
		{
			// 3-183-1 writes lot 183-1 of the koaza 第３地割 without the word 地割.
			// lg_code=032051 machiaza_id=0054113 is 葛第３地割 in 花巻市.
			name:               "chiwari written as the first number of the lot",
			query:              query("岩手県花巻市葛３－１８３－１", model.CategoryAll),
			wantMatchLevel:     model.MatchLevelParcel,
			wantMatchedAddress: "岩手県花巻市葛第３地割183-1",
		},
		{
			// 49-12 writes lot 12 of the koaza ４９地割, which this town records without 第.
			// lg_code=033669 machiaza_id=0041101 is 耳取４９地割 in 西和賀町.
			name:                 "chiwari recorded without 第",
			query:                query("岩手県和賀郡西和賀町耳取49-12", model.CategoryBasic),
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "岩手県和賀郡西和賀町耳取４９地割",
			wantUnmatchedAddress: []string{"12"},
		},
		{
			// 晴山 has no 第９９地割, and a 地割 of another number is not the one written.
			name:                 "chiwari of a number the town does not have",
			query:                query("岩手県九戸郡軽米町大字晴山99-35", model.CategoryBasic),
			wantMatchLevel:       model.MatchLevelCity,
			wantMatchedAddress:   "岩手県九戸郡軽米町",
			wantUnmatchedAddress: []string{"大字晴山99-35"},
		},
		{
			// 沢内村 wrote 第 before its 地割 until it merged into 西和賀町, which records none.
			// lg_code=033669 machiaza_id=0015106 is 沢内字太田２地割, not １２地割.
			name:               "chiwari written with a 第 the town does not record",
			query:              query("岩手県和賀郡西和賀町沢内字太田第2地割81番地1", model.CategoryAll),
			wantMatchLevel:     model.MatchLevelParcel,
			wantMatchedAddress: "岩手県和賀郡西和賀町沢内字太田２地割81-1",
		},
		{
			// lg_code=032051 machiaza_id=0010103 is 石鳥谷町北寺林第１１地割.
			name:               "chiwari written without the 第 the town records",
			query:              query("岩手県花巻市石鳥谷町北寺林11地割107-1", model.CategoryAll),
			wantMatchLevel:     model.MatchLevelParcel,
			wantMatchedAddress: "岩手県花巻市石鳥谷町北寺林第１１地割107-1",
		},
		{
			// ABR writes 八ツ口, lg_code=182109 machiaza_id=0206000, and has no koaza under it.
			name:                 "small kana and an unknown numbered koaza",
			query:                query("福井県坂井市丸岡町八ッ口第２号４番地１", model.CategoryAll),
			wantMatchLevel:       model.MatchLevelMachiaza,
			wantMatchedAddress:   "福井県坂井市丸岡町八ツ口",
			wantUnmatchedAddress: []string{"第2号4-1"},
		},
		{
			// ABR has チヨロベツ, lg_code=016616 machiaza_id=0032102, next to チョロベツ沢.
			name:               "small kana where a longer name has it",
			query:              query("北海道釧路郡釧路町大字昆布森村字チョロベツ76番地10", model.CategoryAll),
			wantMatchLevel:     model.MatchLevelParcel,
			wantMatchedAddress: "北海道釧路郡釧路町大字昆布森村字チヨロベツ76-10",
		},
		{
			// ABR has 原庄右エ門, lg_code=044458 machiaza_id=0628000, next to 原庄右ェ門前.
			name:               "full-size kana where a longer name has the small one",
			query:              query("宮城県加美郡加美町字原庄右ェ門21番地", model.CategoryAll),
			wantMatchLevel:     model.MatchLevelParcel,
			wantMatchedAddress: "宮城県加美郡加美町字原庄右エ門21",
		},
		{
			// ABR records 七ッ池町 with residential numbers and 七ツ池町 with parcels as two towns.
			// lg_code=072036 machiaza_id=0027000 is 七ッ池町.
			name:               "small kana of a town recorded in both sizes",
			query:              query("福島県郡山市七ッ池町17", model.CategoryAll),
			wantMatchLevel:     model.MatchLevelResidentialBlock,
			wantMatchedAddress: "福島県郡山市七ッ池町17",
		},
		{
			// 町 is left out, so both towns are as near, and the one written in the same size is taken.
			// lg_code=072036 machiaza_id=0246000 is 七ツ池町.
			name:                 "full-size kana of a town recorded in both sizes, 町 left out",
			query:                query("福島県郡山市七ツ池２番地の２", model.CategoryAll),
			wantMatchLevel:       model.MatchLevelMachiaza,
			wantMatchedAddress:   "福島県郡山市七ツ池町",
			wantUnmatchedAddress: []string{"2-2"},
		},
		{
			// The branch of a parcel number keeps its size: 96-ツ exists, 96-ッ does not.
			name:                 "small kana as the branch of a parcel number",
			query:                query("福島県福島市町庭坂字深沢96番地ッ", model.CategoryAll),
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "福島県福島市町庭坂字深沢",
			wantUnmatchedAddress: []string{"96-ッ"},
		},
		{
			// ABR writes ヵ where addresses write ヶ, lg_code=283011 machiaza_id=0014123.
			name:               "small ke for the small ka of ABR",
			query:              query("兵庫県川辺郡猪名川町木津字正ヶ本1", model.CategoryAll),
			wantMatchLevel:     model.MatchLevelParcel,
			wantMatchedAddress: "兵庫県川辺郡猪名川町木津字正ヵ本1",
		},
		{
			// A name of katakana alone is not searched fuzzily, lg_code=392022 machiaza_id=0010306.
			name:               "small ke for the small ka of ABR in a katakana name",
			query:              query("高知県室戸市元イヲヶハナ", model.CategoryAll),
			wantMatchLevel:     model.MatchLevelMachiazaDetail,
			wantMatchedAddress: "高知県室戸市元イヲヵハナ",
		},
		{
			// ㇱ is a small form of シ, lg_code=024431 machiaza_id=0005181.
			name:               "full-size kana for a small kana of the phonetic extensions",
			query:              query("青森県三戸郡田子町大字田子字水無シ3", model.CategoryAll),
			wantMatchLevel:     model.MatchLevelParcel,
			wantMatchedAddress: "青森県三戸郡田子町大字田子字水無ㇱ3",
		},
		{
			// Without the 地割, the address stops at 川目町, a town of another name.
			// lg_code=032018 machiaza_id=0095101 is 川目第１地割.
			name:                 "chiwari left out where another town is found first",
			query:                query("岩手県盛岡市川目1-1", model.CategoryAll),
			wantMatchLevel:       model.MatchLevelMachiazaDetail,
			wantMatchedAddress:   "岩手県盛岡市川目第１地割",
			wantUnmatchedAddress: []string{"1"},
		},
		{
			// ABR records 大ケ生 without 地割 and 大ヶ生 with them as two towns.
			// lg_code=032018 machiaza_id=0286101 is 大ヶ生３２地割.
			name:               "chiwari left out under a town recorded twice",
			query:              query("岩手県盛岡市大ヶ生32-1", model.CategoryAll),
			wantMatchLevel:     model.MatchLevelParcel,
			wantMatchedAddress: "岩手県盛岡市大ヶ生３２地割1",
		},
		{
			// The lot is found under the town as written, so 94 is not read as a 地割.
			// lg_code=033014 machiaza_id=0041000 is 七ツ森 in 雫石町.
			name:               "lot found without reading a chiwari",
			query:              query("岩手県岩手郡雫石町七ッ森９４番地７９", model.CategoryAll),
			wantMatchLevel:     model.MatchLevelParcel,
			wantMatchedAddress: "岩手県岩手郡雫石町七ツ森94-79",
		},
		{
			// 1Ｆ－Ｂ in the building name is not a branch of the lot.
			// lg_code=122076 machiaza_id=0076000 is 根本.
			name:                 "letter after hyphen is not a lot branch",
			query:                query("千葉県松戸市根本１４番地の２パークスカイタワー松戸１Ｆ－Ｂ", model.CategoryAll),
			wantMatchLevel:       model.MatchLevelParcel,
			wantMatchedAddress:   "千葉県松戸市根本14-2",
			wantUnmatchedAddress: []string{"パークスカイタワー松戸1F-B"},
		},
		{
			// The closer spelling wins over a less similar town that reaches a
			// deeper level.
			// lg_code=261017 machiaza_id=0098000 is 上賀茂蟬ケ垣内町.
			name:                 "score ranks before match level",
			query:                query("京都府京都市北区上賀茂蝉ケ垣内町５１番地", model.CategoryAll),
			wantMatchLevel:       model.MatchLevelMachiaza,
			wantMatchedAddress:   "京都府京都市北区上賀茂蟬ケ垣内町",
			wantUnmatchedAddress: []string{"51"},
		},
		{
			// The ward that holds the lot is inserted, and weaker matches in
			// other wards do not leave the ward undecided.
			// lg_code=141518 machiaza_id=0001000 is 田名 in 緑区.
			name:               "ward inserted for designated city",
			query:              query("神奈川県相模原市田名２１９０番地１", model.CategoryAll),
			wantMatchLevel:     model.MatchLevelParcel,
			wantMatchedAddress: "神奈川県相模原市緑区田名2190-1",
		},
	}
	for _, category := range []model.Category{model.CategoryParcel, model.CategoryResidential} {
		tests = append(tests,
			normalizeTestCase{
				// The misspelled city is corrected without a prefecture.
				// lg_code=102016 machiaza_id=0030001 is 大手町一丁目 in 前橋市.
				name:                 "misspelled city without prefecture " + string(category),
				query:                query("前檎市大手町1丁目1-1", category),
				wantMatchLevel:       model.MatchLevelMachiazaDetail,
				wantMatchedAddress:   "群馬県前橋市大手町一丁目",
				wantUnmatchedAddress: []string{"1-1"},
			},
			normalizeTestCase{
				// The town is looked up under the city corrected from 鷹栖村.
				// lg_code=014524 machiaza_id=0001106 is 10線3号 in 鷹栖町.
				name:               "town under corrected city " + string(category),
				query:              query("北海道上川郡鷹栖村10線3号", category),
				wantMatchLevel:     model.MatchLevelMachiazaDetail,
				wantMatchedAddress: "北海道上川郡鷹栖町１０線３号",
			},
		)
	}
	runNormalizeTests(t, tests)
}
