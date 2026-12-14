package matching

import "testing"

func TestFirstNumberBeforeBan(t *testing.T) {
	tests := []struct {
		name            string
		numberBeforeBan string
		numbers         []string
		want            bool
	}{
		{"block and number", "2", []string{"2", "9"}, true},
		{"block only", "2", []string{"2"}, true},
		{"room number before 号", "2", []string{"2", "9", "101"}, true},
		{"番 after the second number", "9", []string{"2", "9", "3"}, false},
		{"hyphens", "", []string{"2", "9"}, false},
		{"no number", "2", nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := &normalizeInput{Form: addressForm{NumberBeforeBan: tt.numberBeforeBan}, SearchAddr: parsedAddress{Numbers: tt.numbers}}
			if got := firstNumberBeforeBan(input); got != tt.want {
				t.Errorf("firstNumberBeforeBan(%q, %v) = %v, want %v", tt.numberBeforeBan, tt.numbers, got, tt.want)
			}
		})
	}
}
