package matching

import (
	"testing"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
)

func TestWritesBlockAndNumber(t *testing.T) {
	tests := []struct {
		name        string
		addressType model.NormalizeCategory
		numbers     []string
		want        bool
	}{
		{"block and number", model.NormalizeCategoryResidential, []string{"2", "9"}, true},
		{"block only", model.NormalizeCategoryResidential, []string{"2"}, true},
		{"three numbers", model.NormalizeCategoryResidential, []string{"2", "9", "3"}, false},
		{"lot number", model.NormalizeCategoryParcel, []string{"2", "9"}, false},
		{"hyphens", model.NormalizeCategoryUndetermined, []string{"2", "9"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := &normalizeInput{AddressType: tt.addressType, SearchAddr: parsedAddress{Numbers: tt.numbers}}
			if got := writesBlockAndNumber(input); got != tt.want {
				t.Errorf("writesBlockAndNumber(%v, %v) = %v, want %v", tt.addressType, tt.numbers, got, tt.want)
			}
		})
	}
}
