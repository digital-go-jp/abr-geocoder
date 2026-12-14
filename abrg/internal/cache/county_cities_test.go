package cache

import (
	"reflect"
	"testing"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/transform"
)

func TestCountyCities(t *testing.T) {
	tests := []struct {
		name  string
		towns []countyTown
		want  map[string]map[string]string
	}{
		{
			name:  "town keyed by NameKey",
			towns: []countyTown{{"宮城県", "七ヶ浜町", "宮城郡"}},
			want:  map[string]map[string]string{"宮城県": {transform.NameKey("七ケ浜町"): "宮城郡"}},
		},
		{
			name:  "same name in two prefectures",
			towns: []countyTown{{"北海道", "池田町", "中川郡"}, {"岐阜県", "池田町", "揖斐郡"}},
			want:  map[string]map[string]string{"北海道": {"池田町": "中川郡"}, "岐阜県": {"池田町": "揖斐郡"}},
		},
		{
			name:  "name in two counties of a prefecture is left out",
			towns: []countyTown{{"北海道", "泊村", "古宇郡"}, {"北海道", "泊村", "国後郡"}, {"北海道", "釧路町", "釧路郡"}},
			want:  map[string]map[string]string{"北海道": {"釧路町": "釧路郡"}},
		},
		{
			name:  "spellings of one key in three counties are left out",
			towns: []countyTown{{"X県", "七ケ浜町", "A郡"}, {"X県", "七ケ浜町", "B郡"}, {"X県", "七ヶ浜町", "C郡"}},
			want:  map[string]map[string]string{"X県": {}},
		},
		{
			name:  "spellings of one key in one county",
			towns: []countyTown{{"X県", "七ケ浜町", "A郡"}, {"X県", "七ヶ浜町", "A郡"}},
			want:  map[string]map[string]string{"X県": {transform.NameKey("七ヶ浜町"): "A郡"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := countyCities(tt.towns); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("countyCities() = %v, want %v", got, tt.want)
			}
		})
	}
}
