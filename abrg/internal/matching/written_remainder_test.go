package matching

import "testing"

func TestWrittenRemainder(t *testing.T) {
	tests := []struct {
		name        string
		addressPart string
		searchTail  string
		want        string
	}{
		{name: "字 before the town", addressPart: "竜ヶ崎市字米町3903", searchTail: "米町:3903", want: "字米町3903"},
		{name: "大字 before the town", addressPart: "茨城県竜ヶ崎市大字米町3903", searchTail: "米町:3903", want: "大字米町3903"},
		{name: "nothing dropped", addressPart: "竜ヶ崎市米町3903", searchTail: "米町:3903", want: "米町3903"},
		{name: "old ward after the city", addressPart: "浜松巿中区板屋町", searchTail: "中区板屋町", want: "中区板屋町"},
		{name: "no end reads as the search tail", addressPart: "竜ヶ崎市", searchTail: "東:16-48", want: "東16-48"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := writtenRemainder(tt.addressPart, tt.searchTail); got != tt.want {
				t.Errorf("writtenRemainder(%q, %q) = %q, want %q", tt.addressPart, tt.searchTail, got, tt.want)
			}
		})
	}
}
