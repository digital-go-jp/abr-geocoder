package unmatched

import (
	"slices"
	"testing"
)

// The tests in this file pin the current behavior of the unmatched extraction
// heuristics so that refactoring cannot change it unnoticed. Expected values
// are the observed output of the current implementation.

func TestExtractUnmatchedParts_CaseTable(t *testing.T) {
	tests := []struct {
		name           string
		normalizedAddr string
		matchedAddr    string
		searchAddr     string
		want           []string
	}{
		{
			name:           "at without colon extracts numbers after at",
			normalizedAddr: "北海道小樽市入船3丁目4-1",
			matchedAddr:    "北海道小樽市入船3丁目",
			searchAddr:     "小樽市入船3@4-1",
			want:           []string{"4-1"},
		},
		{
			name:           "at without colon and nothing after at means full match",
			normalizedAddr: "文京区大塚一丁目",
			matchedAddr:    "東京都文京区大塚1丁目",
			searchAddr:     "文京区大塚1@",
			want:           nil,
		},
		{
			name:           "no colon nor at extracts suffix of normalized beyond matched",
			normalizedAddr: "愛知県清須市助七一",
			matchedAddr:    "愛知県清須市助七",
			searchAddr:     "清須市助七1",
			want:           []string{"一"},
		},
		{
			name:           "no colon nor at falls back to trailing numbers of searchAddr",
			normalizedAddr: "神戸市中央区磯上通8丁目3-5",
			matchedAddr:    "兵庫県神戸市中央区磯上通8丁目",
			searchAddr:     "神戸市中央区磯上通8丁目3-5",
			want:           []string{"3-5"},
		},
		{
			// The koaza name ends in a kanji numeral, so searchAddr ends in a
			// digit that belongs to the name rather than to a lot number.
			name:           "no colon nor at and matched in full leaves nothing unmatched",
			normalizedAddr: "宮城県石巻市広渕字女形二",
			matchedAddr:    "宮城県石巻市広渕字女形二",
			searchAddr:     "石巻市広渕女形2",
			want:           nil,
		},
		{
			name:           "koaza prefix before colon is prepended to unmatched numbers",
			normalizedAddr: "佐賀県嬉野市嬉野町下野長波須ハ丙1234",
			matchedAddr:    "佐賀県嬉野市嬉野町大字下野",
			searchAddr:     "嬉野市嬉野町下野長波須ハ丙:1234",
			want:           []string{"長波須ハ丙1234"},
		},
		{
			name:           "chome consumed as bare number after colon",
			normalizedAddr: "東京都文京区大塚2",
			matchedAddr:    "東京都文京区大塚二丁目",
			searchAddr:     "文京区大塚:2",
			want:           nil,
		},
		{
			name:           "colon with trailing empty after part keeps matched address",
			normalizedAddr: "東京都港区虎ノ門1",
			matchedAddr:    "東京都港区虎ノ門1丁目",
			searchAddr:     "港区虎ノ門:",
			want:           []string{"東京都港区虎ノ門1丁目"},
		},
		{
			name:           "building names only when everything matched",
			normalizedAddr: "東京都渋谷区神宮前 タワーB 2階",
			matchedAddr:    "東京都渋谷区神宮前",
			searchAddr:     "",
			want:           []string{"タワーB", "2階"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ExtractUnmatchedParts(Addresses{Normalized: tt.normalizedAddr, Matched: tt.matchedAddr, Search: tt.searchAddr})
			if !slices.Equal(got, tt.want) {
				t.Errorf("ExtractUnmatchedParts(%q, %q, %q) = %v, want %v",
					tt.normalizedAddr, tt.matchedAddr, tt.searchAddr, got, tt.want)
			}
		})
	}
}

func TestExtractUnmatchedWithColon(t *testing.T) {
	tests := []struct {
		name             string
		originalAddr     string
		standardizedPart string
		matchedAddr      string
		beforeColon      string
		afterColon       string
		want             string
	}{
		{
			name:             "chome in matched strips leading chome number",
			originalAddr:     "東京都文京区大塚1-0",
			standardizedPart: "東京都文京区大塚1-0",
			matchedAddr:      "東京都文京区大塚1丁目",
			beforeColon:      "文京区大塚",
			afterColon:       "1-0",
			want:             "0",
		},
		{
			name:             "no chome keeps after part as-is",
			originalAddr:     "東京都中央区八丁堀12-7",
			standardizedPart: "東京都中央区八丁堀12-7",
			matchedAddr:      "東京都中央区八丁堀",
			beforeColon:      "中央区8丁堀",
			afterColon:       "12-7",
			want:             "12-7",
		},
		{
			name:             "koaza prefix from beforeColon prepended",
			originalAddr:     "佐賀県嬉野市嬉野町下野長波須ハ丙1234",
			standardizedPart: "佐賀県嬉野市嬉野町下野長波須ハ丙1234",
			matchedAddr:      "佐賀県嬉野市嬉野町大字下野",
			beforeColon:      "嬉野市嬉野町下野長波須ハ丙",
			afterColon:       "1234",
			want:             "長波須ハ丙1234",
		},
		{
			name:             "koaza recovered from standardized part with aza marker stripped",
			originalAddr:     "宮城県登米市迫町佐沼字家六15",
			standardizedPart: "宮城県登米市迫町佐沼字家六15",
			matchedAddr:      "宮城県登米市迫町佐沼",
			beforeColon:      "登米市迫町佐沼",
			afterColon:       "15",
			want:             "家六15",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := extractUnmatchedWithColon(tt.originalAddr, tt.standardizedPart, tt.matchedAddr, tt.beforeColon, tt.afterColon)
			if got != tt.want {
				t.Errorf("extractUnmatchedWithColon(%q, %q, %q, %q, %q) = %q, want %q",
					tt.originalAddr, tt.standardizedPart, tt.matchedAddr, tt.beforeColon, tt.afterColon, got, tt.want)
			}
		})
	}
}

func TestExtractUnmatchedWithColonAt(t *testing.T) {
	tests := []struct {
		name             string
		originalAddr     string
		standardizedPart string
		matchedAddr      string
		beforeColon      string
		afterColon       string
		want             string
	}{
		{
			name:             "chome matched returns after colon",
			originalAddr:     "東京都千代田区紀尾井町1-3",
			standardizedPart: "東京都千代田区紀尾井町1-3",
			matchedAddr:      "東京都千代田区紀尾井町1丁目",
			beforeColon:      "千代田区紀尾井町1@",
			afterColon:       "3",
			want:             "3",
		},
		{
			name:             "name after at not in matched is prepended",
			originalAddr:     "大阪府大阪市中央区久太郎町4丁目渡辺3",
			standardizedPart: "大阪府大阪市中央区久太郎町4丁目渡辺3",
			matchedAddr:      "大阪府大阪市中央区久太郎町4丁目",
			beforeColon:      "大阪市中央区久太郎町4@渡辺",
			afterColon:       "3",
			want:             "渡辺3",
		},
		{
			name:             "only the name up to a second at is prepended",
			originalAddr:     "大阪府大阪市中央区久太郎町4丁目渡辺別館3",
			standardizedPart: "大阪府大阪市中央区久太郎町4丁目渡辺別館3",
			matchedAddr:      "大阪府大阪市中央区久太郎町4丁目",
			beforeColon:      "大阪市中央区久太郎町4@渡辺@別館",
			afterColon:       "3",
			want:             "渡辺3",
		},
		{
			name:             "name after at already in matched is dropped",
			originalAddr:     "大分県佐伯市京町8丁目横町63",
			standardizedPart: "大分県佐伯市京町8丁目横町63",
			matchedAddr:      "大分県佐伯市京町8丁目横町",
			beforeColon:      "佐伯市京町8@横町",
			afterColon:       "63",
			want:             "63",
		},
		{
			name:             "chome not matched includes chome in unmatched",
			originalAddr:     "東京都千代田区紀尾井町一丁目3",
			standardizedPart: "東京都千代田区紀尾井町1丁目3",
			matchedAddr:      "東京都千代田区紀尾井町",
			beforeColon:      "千代田区紀尾井町1@",
			afterColon:       "3",
			want:             "1丁目3",
		},
		{
			name:             "chome pattern missing from standardized combines with hyphen",
			originalAddr:     "東京都千代田区紀尾井町1-3",
			standardizedPart: "東京都千代田区紀尾井町1-3",
			matchedAddr:      "東京都千代田区紀尾井町",
			beforeColon:      "千代田区紀尾井町1@",
			afterColon:       "3",
			want:             "1-3",
		},
		{
			name:             "no chome digits before at returns after colon",
			originalAddr:     "東京都港区虎ノ門5",
			standardizedPart: "東京都港区虎ノ門5",
			matchedAddr:      "東京都港区虎ノ門",
			beforeColon:      "港区虎ノ門@",
			afterColon:       "5",
			want:             "5",
		},
		{
			name:             "no chome digits and empty after colon returns matched address",
			originalAddr:     "東京都港区虎ノ門",
			standardizedPart: "東京都港区虎ノ門",
			matchedAddr:      "東京都港区虎ノ門",
			beforeColon:      "港区虎ノ門@",
			afterColon:       "",
			want:             "東京都港区虎ノ門",
		},
		{
			name:             "at at index zero returns after colon",
			originalAddr:     "原宿1",
			standardizedPart: "原宿1",
			matchedAddr:      "原宿",
			beforeColon:      "@原宿",
			afterColon:       "1",
			want:             "1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := extractUnmatchedWithColonAt(tt.originalAddr, tt.standardizedPart, tt.matchedAddr, tt.beforeColon, tt.afterColon)
			if got != tt.want {
				t.Errorf("extractUnmatchedWithColonAt(%q, %q, %q, %q, %q) = %q, want %q",
					tt.originalAddr, tt.standardizedPart, tt.matchedAddr, tt.beforeColon, tt.afterColon, got, tt.want)
			}
		})
	}
}

func TestExtractUnmatchedWithColonNoAt(t *testing.T) {
	tests := []struct {
		name             string
		originalAddr     string
		standardizedPart string
		matchedAddr      string
		afterColon       string
		want             string
	}{
		{
			name:             "leading number matching chome in matched is stripped",
			originalAddr:     "東京都文京区大塚1-0",
			standardizedPart: "東京都文京区大塚1-0",
			matchedAddr:      "東京都文京区大塚1丁目",
			afterColon:       "1-0",
			want:             "0",
		},
		{
			name:             "leading number matching chome in standardized is stripped",
			originalAddr:     "東京都豊島区長崎3丁目5-3-2414",
			standardizedPart: "東京都豊島区長崎3丁目5-3-2414",
			matchedAddr:      "東京都豊島区長崎",
			afterColon:       "3-5-3-2414",
			want:             "5-3-2414",
		},
		{
			name:             "no chome pattern keeps after colon as-is",
			originalAddr:     "東京都中央区八丁堀12-7",
			standardizedPart: "東京都中央区八丁堀12-7",
			matchedAddr:      "東京都中央区八丁堀",
			afterColon:       "12-7",
			want:             "12-7",
		},
		{
			name:             "digits with trailing hyphen consumed as chome",
			originalAddr:     "東京都港区虎ノ門1-",
			standardizedPart: "東京都港区虎ノ門1-",
			matchedAddr:      "東京都港区虎ノ門",
			afterColon:       "1-",
			want:             "",
		},
		{
			name:             "bare number consumed by kanji chome",
			originalAddr:     "東京都文京区大塚2",
			standardizedPart: "東京都文京区大塚2",
			matchedAddr:      "東京都文京区大塚二丁目",
			afterColon:       "2",
			want:             "",
		},
		{
			name:             "go number restored from original kanji form",
			originalAddr:     "北海道石狩市花川北一条一丁目一号",
			standardizedPart: "北海道石狩市花川北一条一丁目一号",
			matchedAddr:      "北海道石狩市花川北一条1丁目",
			afterColon:       "1号",
			want:             "一号",
		},
		{
			name:             "bare number without chome kept as-is",
			originalAddr:     "東京都中央区八丁堀45",
			standardizedPart: "東京都中央区八丁堀45",
			matchedAddr:      "東京都中央区八丁堀",
			afterColon:       "45",
			want:             "45",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := extractUnmatchedWithColonNoAt(tt.originalAddr, tt.standardizedPart, tt.matchedAddr, tt.afterColon)
			if got != tt.want {
				t.Errorf("extractUnmatchedWithColonNoAt(%q, %q, %q, %q) = %q, want %q",
					tt.originalAddr, tt.standardizedPart, tt.matchedAddr, tt.afterColon, got, tt.want)
			}
		})
	}
}

func TestExtractUnmatchedPrefixFromBeforeColon(t *testing.T) {
	tests := []struct {
		name        string
		beforeColon string
		matchedAddr string
		want        string
	}{
		{
			name:        "koaza after matched prefix",
			beforeColon: "嬉野市嬉野町下野長波須ハ丙",
			matchedAddr: "佐賀県嬉野市嬉野町大字下野",
			want:        "長波須ハ丙",
		},
		{
			name:        "town matched in another kana size",
			beforeColon: "坂井市丸岡町8ッ口第2号",
			matchedAddr: "福井県坂井市丸岡町八ツ口",
			want:        "第2号",
		},
		{
			name:        "small kana of the unmatched part kept",
			beforeColon: "坂井市丸岡町8ツ口3ッ屋",
			matchedAddr: "福井県坂井市丸岡町八ッ口",
			want:        "3ッ屋",
		},
		{
			name:        "exact match yields empty",
			beforeColon: "嬉野市嬉野町下野",
			matchedAddr: "佐賀県嬉野市嬉野町大字下野",
			want:        "",
		},
		{
			name:        "suffix search when matched is not a prefix",
			beforeColon: "嬉野町下野長波須ハ丙",
			matchedAddr: "佐賀県嬉野市嬉野町大字下野",
			want:        "長波須ハ丙",
		},
		{
			name:        "no overlap yields empty",
			beforeColon: "全然違う住所",
			matchedAddr: "佐賀県嬉野市嬉野町大字下野",
			want:        "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := extractUnmatchedPrefixFromBeforeColon(tt.beforeColon, tt.matchedAddr)
			if got != tt.want {
				t.Errorf("extractUnmatchedPrefixFromBeforeColon(%q, %q) = %q, want %q",
					tt.beforeColon, tt.matchedAddr, got, tt.want)
			}
		})
	}
}

func TestExtractUnmatchedWithAt(t *testing.T) {
	tests := []struct {
		searchAddr string
		want       string
	}{
		{"中央区入舟3@4-1", "4-1"},
		{"文京区大塚1@", ""},
		{"文京区大塚1", ""},
		{"", ""},
	}

	for _, tt := range tests {
		if got := extractUnmatchedWithAt(tt.searchAddr); got != tt.want {
			t.Errorf("extractUnmatchedWithAt(%q) = %q, want %q", tt.searchAddr, got, tt.want)
		}
	}
}

func TestStripAzaMarker(t *testing.T) {
	tests := []struct {
		s    string
		want string
	}{
		{"字", ""},
		{"字家六", "家六"},
		{"字家陸", "家陸"},
		{"字上ノ原", "字上ノ原"},
		{"上ノ原", "上ノ原"},
	}

	for _, tt := range tests {
		if got := StripAzaMarker(tt.s); got != tt.want {
			t.Errorf("StripAzaMarker(%q) = %q, want %q", tt.s, got, tt.want)
		}
	}
}

func TestExtractOriginalGoNumber(t *testing.T) {
	tests := []struct {
		originalAddr string
		want         string
		wantOK       bool
	}{
		{"北海道石狩市花川北一条一丁目一号", "一号", true},
		{"東京都港区虎ノ門1番23号", "23号", true},
		{"号", "", false},
		{"東京都港区虎ノ門", "", false},
	}

	for _, tt := range tests {
		got, ok := extractOriginalGoNumber(tt.originalAddr)
		if got != tt.want || ok != tt.wantOK {
			t.Errorf("extractOriginalGoNumber(%q) = (%q, %v), want (%q, %v)",
				tt.originalAddr, got, ok, tt.want, tt.wantOK)
		}
	}
}

func TestIsAllDigits(t *testing.T) {
	tests := []struct {
		s    string
		want bool
	}{
		{"123", true},
		{"0", true},
		{"", false},
		{"12a", false},
		{"１２３", false},
		{"1-2", false},
	}

	for _, tt := range tests {
		if got := isAllDigits(tt.s); got != tt.want {
			t.Errorf("isAllDigits(%q) = %v, want %v", tt.s, got, tt.want)
		}
	}
}

func TestSplitStandardizedAddress(t *testing.T) {
	tests := []struct {
		normalizedAddr string
		wantAddr       string
		wantBuilding   []string
	}{
		{"東京都中央区八丁堀4丁目12-7 サニービル4階D号", "東京都中央区八丁堀4丁目12-7", []string{"サニービル4階D号"}},
		{"渋谷区神宮前1-1 表参道ビル 3階 301号室", "渋谷区神宮前1-1", []string{"表参道ビル", "3階", "301号室"}},
		{"渋谷区神宮前1-1", "渋谷区神宮前1-1", []string{}},
		{"", "", []string{}},
	}

	for _, tt := range tests {
		gotAddr, gotBuilding := SplitStandardizedAddress(tt.normalizedAddr)
		if gotAddr != tt.wantAddr || !slices.Equal(gotBuilding, tt.wantBuilding) {
			t.Errorf("SplitStandardizedAddress(%q) = (%q, %v), want (%q, %v)",
				tt.normalizedAddr, gotAddr, gotBuilding, tt.wantAddr, tt.wantBuilding)
		}
	}
}
