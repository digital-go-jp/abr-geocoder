package matching

import "testing"

func TestSplitAfterChome(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		want   string
		wantOK bool
	}{
		{name: "text after chome", input: "北4条西6丁目自治会館5F", want: "北4条西6丁目 自治会館5F", wantOK: true},
		{name: "lot number running into a name", input: "相模大野7丁目35パークスクエア相模大野1-506", want: "相模大野7丁目35 パークスクエア相模大野1-506", wantOK: true},
		{name: "lot number with a branch running into a name", input: "桜木町2丁目194-2Y.Sビル3階", want: "桜木町2丁目194-2 Y.Sビル3階", wantOK: true},
		{name: "number written with 号", input: "中島通り1丁目37号", want: "中島通り1丁目 37号", wantOK: true},
		{name: "number written with 番", input: "北長狭通3丁目167番屋敷ノ5", want: "北長狭通3丁目 167番屋敷ノ5", wantOK: true},
		{name: "koaza after chome", input: "守山5丁目字仁王ケ町146-7", want: "守山5丁目 字仁王ケ町146-7", wantOK: true},
		{name: "chome in kanji numerals", input: "虎ノ門一丁目第22号", want: "虎ノ門一丁目 第22号", wantOK: true},
		{name: "text after the first space is kept", input: "桜井1丁目甲1613-12 山田ビル", want: "桜井1丁目 甲1613-12 山田ビル", wantOK: true},
		{name: "number of a floor", input: "虎ノ門1丁目2階", want: "虎ノ門1丁目 2階", wantOK: true},
		{name: "lot number before a building named F", input: "天美我堂1丁目7F棟207", want: "天美我堂1丁目7 F棟207", wantOK: true},
		{name: "lot number before F and a room number", input: "笠間3丁目45F404", want: "笠間3丁目45 F404", wantOK: true},
		{name: "lot number before F alone", input: "虎ノ門1丁目3F", want: "虎ノ門1丁目3 F", wantOK: true},
		{name: "number of a building", input: "玉川2丁目2棟3号室", want: "玉川2丁目 2棟3号室", wantOK: true},
		{name: "lot number before a name starting with F", input: "虎ノ門1丁目3FISビル", want: "虎ノ門1丁目3 FISビル", wantOK: true},
		{name: "hyphen before a lot number running into a name", input: "入間川3丁目-2-17パレストーホー202", want: "入間川3丁目2-17 パレストーホー202", wantOK: true},
		{name: "hyphen before a number written with 号", input: "堀木1丁目-2-6-208号サニータウン堀木", want: "堀木1丁目 2-6-208号サニータウン堀木", wantOK: true},
		{name: "hyphen before a name", input: "虎ノ門1丁目-山田ビル", want: "虎ノ門1丁目 山田ビル", wantOK: true},
		{name: "two hyphens before a name", input: "虎ノ門1丁目--山田ビル", want: "虎ノ門1丁目 山田ビル", wantOK: true},
		{name: "hyphen before a lot number and F", input: "虎ノ門1丁目-3F山田ビル", want: "虎ノ門1丁目3 F山田ビル", wantOK: true},
		{name: "hyphen between a lot number and a name starting with a unit", input: "若松町3丁目16-区民センター505", want: "若松町3丁目16 区民センター505", wantOK: true},
		{name: "hyphen between a lot number and a name", input: "若松町3丁目16-サンコリーヌタワー505", want: "若松町3丁目16 サンコリーヌタワー505", wantOK: true},
		{name: "hyphen between a lot number and a name starting with F", input: "虎ノ門1丁目3-F棟207", want: "虎ノ門1丁目3 F棟207", wantOK: true},
		{name: "hyphen between a lot number with branches and a name", input: "本町1丁目18-11-レクセルマンション船橋303号", want: "本町1丁目18-11 レクセルマンション船橋303号", wantOK: true},
		{name: "second chome in a building name", input: "本町1丁目18-11-第2丁目ビル", want: "本町1丁目18-11 第2丁目ビル", wantOK: true},
		{name: "hyphen before a lot number alone", input: "本野ケ原4丁目-119"},
		{name: "lot number alone", input: "虎ノ門1丁目24"},
		{name: "lot number with branches", input: "虎ノ門1丁目18-11"},
		{name: "chome alone", input: "虎ノ門1丁目"},
		{name: "text already split off", input: "虎ノ門1丁目 山田ビル"},
		{name: "no chome", input: "紀尾井町1-3山田ビル"},
		{name: "丁目 after a character that is not a numeral", input: "元丁目ビル1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := splitAfterChome(tt.input)
			if got != tt.want || ok != tt.wantOK {
				t.Errorf("splitAfterChome(%q) = %q, %v, want %q, %v", tt.input, got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestSplitAfterMatchedName(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		matched string
		want    string
		wantOK  bool
	}{
		{name: "text after chome", input: "北狭通三丁目24番屋敷", matched: "兵庫県神戸市中央区北長狭通３丁目", want: "北狭通三丁目 24番屋敷", wantOK: true},
		{name: "lot number running into a name", input: "桜丘町四丁目14VORT渋谷桜丘3階", matched: "東京都渋谷区桜丘町", want: "桜丘町四丁目 14VORT渋谷桜丘3階", wantOK: true},
		{name: "town name going on after chome", input: "松原上る二丁目富永町356SAKURAビル", matched: "京都府京都市下京区河原町通松原上る二丁目富永町", want: "松原上る二丁目富永町 356SAKURAビル", wantOK: true},
		{name: "text after the first space is kept", input: "六丁目字南3番先 6街区1画地", matched: "宮城県仙台市若林区六丁目", want: "六丁目 字南3番先 6街区1画地", wantOK: true},
		{name: "another town name after chome", input: "白川橋東入四丁目中之町203", matched: "京都府京都市東山区三条通白川橋東入二丁目西町", want: "白川橋東入四丁目 中之町203", wantOK: true},
		{name: "nothing after the town name", input: "松原上る二丁目富永町", matched: "京都府京都市下京区河原町通松原上る二丁目富永町"},
		{name: "chome alone", input: "虎ノ門1丁目", matched: "東京都港区虎ノ門１丁目"},
		{name: "no chome", input: "紀尾井町1-3山田ビル", matched: "東京都千代田区紀尾井町"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := splitAfterMatchedName(tt.input, tt.matched)
			if got != tt.want || ok != tt.wantOK {
				t.Errorf("splitAfterMatchedName(%q, %q) = %q, %v, want %q, %v", tt.input, tt.matched, got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestNameContinuesAfterChome(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{input: "京都府京都市伏見区京町八丁目横町", want: true},
		{input: "福井県小浜市山王前一丁目第２２号", want: true},
		{input: "東京都港区虎ノ門１丁目", want: false},
		{input: "東京都千代田区紀尾井町", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			if got := nameContinuesAfterChome(tt.input); got != tt.want {
				t.Errorf("nameContinuesAfterChome(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}
