package util

import "testing"

func TestEditDistance(t *testing.T) {
	tests := []struct {
		name string
		a, b string
		want int
	}{
		{"equal", "霞ガ関1@", "霞ガ関1@", 0},
		{"both empty", "", "", 0},
		{"digit substituted", "霞ガ関1@", "霞ガ関2@", 1},
		{"digit inserted", "霞ガ関1", "霞ガ関12", 1},
		{"kanji substituted", "霞ガ関", "霞ガ席", 3},
		{"kana deleted", "霞ガ関", "霞関", 3},
		{"kanji against empty", "", "霞関", 6},
		{"kanji substituted and ASCII deleted", "霞ガ席1", "霞ガ関1@", 4},
		{"kanji for a digit", "9段", "九段", 3},
		{"characters swapped", "関霞", "霞関", 6},
		{"digits do not pay for a kanji", "晴山-35", "晴山割", 5},
		{"kanji for one ASCII character", "晴山3", "晴山割", 3},
		{"small kana for its full-size form", "8ッ口", "8ツ口", 0},
		{"every small kana", "ッャュョァィゥェォヮ", "ツヤユヨアイウエオワ", 0},
		{"small kana for another kana", "8ッ口", "8ヤ口", 3},
		{"small kana deleted", "8ッ口", "8口", 3},
		{"small kana of the phonetic extensions block", "ㇰㇱㇲㇳㇴㇵㇶㇷㇸㇹㇺㇻㇼㇽㇾㇿ", "クシストヌハヒフヘホムラリルレロ", 0},
		{"small ka is not a small form of カ", "正ヵ本", "正カ本", 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := EditDistance(tt.a, tt.b); got != tt.want {
				t.Errorf("EditDistance(%q, %q) = %d, want %d", tt.a, tt.b, got, tt.want)
			}
			if got := EditDistance(tt.b, tt.a); got != tt.want {
				t.Errorf("EditDistance(%q, %q) = %d, want %d", tt.b, tt.a, got, tt.want)
			}
		})
	}
}

func TestHasSmallKana(t *testing.T) {
	for r := rune(0x3041); r <= 0x31FF; r++ {
		if got, want := HasSmallKana(string(r)), FullSizeKana(r) != r; got != want {
			t.Errorf("HasSmallKana(%q) = %v, want %v", r, got, want)
		}
	}
}

func TestFullSizeKanaOf(t *testing.T) {
	if want := "アイウエオツヤユヨワクシストヌハヒフヘホムラリルレロ"; FullSizeKanaOf != want {
		t.Errorf("FullSizeKanaOf = %q, want %q", FullSizeKanaOf, want)
	}
}
