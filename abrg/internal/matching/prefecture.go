package matching

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/matching/levenshtein"
	"github.com/digital-go-jp/abr-geocoder/abrg/internal/matching/unmatched"
	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
	"github.com/digital-go-jp/abr-geocoder/abrg/internal/repository"
	"github.com/digital-go-jp/abr-geocoder/abrg/internal/transform"
	"github.com/digital-go-jp/abr-geocoder/abrg/internal/util"
)

// queryPrefectureRecord queries DB for prefecture record by pref_code.
func (n *Impl) queryPrefectureRecord(ctx context.Context, prefCode, normalizedAddr string) (*model.MatchedResult, error) {
	pr, err := n.repo.FindPrefecture(ctx, prefCode)
	if err != nil {
		return nil, err
	}
	if pr == nil {
		return nil, nil
	}

	// Build unmatched address parts
	addressPart, buildingParts := unmatched.SplitStandardizedAddress(normalizedAddr)

	unmatchedAddr, _ := strings.CutPrefix(addressPart, pr.PrefName)

	var unmatchedParts []string
	if unmatchedAddr != "" {
		unmatchedParts = append(unmatchedParts, unmatchedAddr)
	}
	unmatchedParts = append(unmatchedParts, buildingParts...)

	return &model.MatchedResult{
		MatchedAddress:   pr.PrefName,
		UnmatchedAddress: unmatchedParts,
		MatchLevel:       model.MatchLevelPrefecture,
		Score:            0.1,
		IDs: model.IDs{
			LgCode: &pr.LgCode,
		},
		StructuredAddress: model.StructuredAddress{
			Pref: &pr.PrefName,
		},
	}, nil
}

// buildCityResult constructs a city-level MatchedResult from a cache_city query row.
//
// NOTE: levenshtein.tryFallbackCitySearchByScore builds a similar city-level result
// but is intentionally a separate implementation:
// it carries the row's coordinates
// and returns the unmatched remainder verbatim (no 番地/width normalization),
// whereas this builder normalizes the remainder with NormalizeUnmatchedNumbers
// and never has coordinates in its source row.
//
// FormatAddress equals the plain pref+county+city+ward concatenation
// only while no administrative name ends or starts with an ASCII digit.
// The premise is verified by repository.TestFormatAddress_CityRowsMatchPlainConcat.
func buildCityResult(cr *repository.CityResult, searchAddr, normalizedAddr string, cityEnd int) *model.MatchedResult {
	sa := model.StructuredAddress{Pref: &cr.Pref, County: cr.County, City: &cr.City, Ward: cr.Ward}
	matchedAddr := model.FormatAddress(&sa)

	unmatchedParts := extractCityUnmatched(matchedAddr, cr.Pref, searchAddr, normalizedAddr, cityEnd)

	return &model.MatchedResult{
		MatchedAddress:   matchedAddr,
		UnmatchedAddress: unmatchedParts,
		MatchLevel:       model.MatchLevelCity,
		Score:            0.3,
		IDs: model.IDs{
			LgCode: &cr.LgCode,
		},
		StructuredAddress: sa,
	}
}

// extractCityUnmatched extracts unmatched address parts for city-level results.
func extractCityUnmatched(matchedAddr, pref, searchAddr, normalizedAddr string, cityEnd int) []string {
	addressPart, buildingParts := unmatched.SplitStandardizedAddress(normalizedAddr)

	var unmatchedAddr string
	if after, found := strings.CutPrefix(addressPart, matchedAddr); found && after != "" {
		unmatchedAddr = after
	} else if after, found := strings.CutPrefix(addressPart, strings.TrimPrefix(matchedAddr, pref)); found && after != "" {
		// Try without pref prefix (for no-pref input like "大阪市天王寺区...")
		// matchedAddr = "大阪府大阪市天王寺区", pref = "大阪府"
		unmatchedAddr = after
	} else if cityEnd < len(searchAddr) {
		// The city is written in another form than ABR records, as in 竜ヶ崎市 for 龍ケ崎市.
		unmatchedAddr = writtenRemainder(addressPart, searchAddr[cityEnd:])
	}

	var unmatchedParts []string
	if unmatchedAddr != "" {
		unmatchedParts = append(unmatchedParts, levenshtein.NormalizeUnmatchedNumbers(unmatchedAddr))
	}
	unmatchedParts = append(unmatchedParts, buildingParts...)
	return unmatchedParts
}

// writtenRemainder returns the longest end of addressPart that the search form writes as searchTail.
// The search form drops what the address writes, such as 字, and unmatched_address keeps it.
// It returns searchTail without its number separator when no end of addressPart gives searchTail.
func writtenRemainder(addressPart, searchTail string) string {
	want := strings.ReplaceAll(searchTail, ":", "")
	for i := range addressPart {
		if searchForm(addressPart[i:]) == want {
			return addressPart[i:]
		}
	}
	return want
}

// searchForm returns s as the search writes it, without the separator before its number.
func searchForm(s string) string {
	s, _ = transform.StandardizeSpecialChars(s)
	s, _ = transform.TextForBasicNormalized(s)
	return strings.ReplaceAll(s, ":", "")
}

// queryCityRecord queries cache_city for a city-level match.
func (n *Impl) queryCityRecord(ctx context.Context, searchAddr, prefCode, normalizedAddr string) (*model.MatchedResult, error) {
	cityEnd := n.cityBoundary.Find(searchAddr)
	if cityEnd <= 0 {
		return nil, nil
	}

	cr, err := n.repo.FindCityRecord(ctx, repository.CityRecordParams{
		CityPart: searchAddr[:cityEnd],
		PrefCode: prefCode,
		Address:  normalizedAddr,
	})
	if err != nil || cr == nil {
		return nil, err
	}
	return buildCityResult(cr, searchAddr, normalizedAddr, cityEnd), nil
}

// queryCityRecordFuzzy returns the city of the prefecture whose name is closest to the one written.
// It serves names with a masked or miswritten character, as in "●橋市".
// The name alone identifies the city when it reports true:
// the two names differ in one character, no other city of the prefecture is as close,
// and the name has at least minFuzzyCityRunes characters.
func (n *Impl) queryCityRecordFuzzy(ctx context.Context, searchAddr, prefCode, normalizedAddr string) (*model.MatchedResult, bool, error) {
	if prefCode == "" || prefCode == model.All {
		return nil, false, nil
	}

	cityEnd := n.cityBoundary.Find(searchAddr)
	if cityEnd <= 0 {
		return nil, false, nil
	}

	cityPart := searchAddr[:cityEnd]
	cr, err := n.repo.FindCityRecordFuzzy(ctx, repository.CityFuzzyParams{
		CityPart:        cityPart,
		PrefCode:        prefCode,
		MaxEditDistance: util.MaxEditDistance(len(cityPart)),
	})
	if err != nil || cr == nil {
		return nil, false, err
	}
	nameIdentifiesCity := cr.SoleOneCharApart && utf8.RuneCountInString(cityPart) >= minFuzzyCityRunes
	return buildCityResult(cr, searchAddr, normalizedAddr, cityEnd), nameIdentifiesCity, nil
}

// minFuzzyCityRunes is the shortest city name that a fuzzy match alone may correct.
// One differing character changes half of a two-character name.
// 東京都 has no 中区, and 港区 is one character away from it.
const minFuzzyCityRunes = 3
