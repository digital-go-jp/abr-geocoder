package char

import "testing"

func TestNarrowASCII(t *testing.T) {
	tests := []struct {
		name, input, want string
	}{
		{"digits", "北１条西２丁目", "北1条西2丁目"},
		{"letters and symbols", "Ａ［国有地］＿～", "A[国有地]_~"},
		{"first and last of the range", "！～", "!~"},
		{"nothing to narrow", "旭ケ丘1丁目", "旭ケ丘1丁目"},
		{"full-width space and katakana stay", "ア　イ", "ア　イ"},
		{"empty", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NarrowASCII(tt.input); got != tt.want {
				t.Errorf("NarrowASCII(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestIsDigit(t *testing.T) {
	for r, want := range map[rune]bool{'0': true, '9': true, '０': true, '９': true, 'a': false, '一': false, '／': false, '：': false} {
		if got := IsDigit(r); got != want {
			t.Errorf("IsDigit(%q) = %v, want %v", r, got, want)
		}
	}
}
