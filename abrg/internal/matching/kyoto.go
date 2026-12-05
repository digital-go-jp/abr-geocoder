package matching

// Kyoto-specific address pattern handling.
// Kyoto uses unique street name patterns (通り名) like "寺町通御池上る".

import (
	"context"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/repository"

	"github.com/digital-go-jp/abr-geocoder/abrg/internal/model"
)

// buildSearchAddrWithoutKyotoSt builds searchAddr for parcel/rsdtdsp searches from structured_address.
// Excludes kyoto_st since parcel/rsdtdsp data doesn't include it.
// e.g., structured_address with kyoto_st="寺町通御池上る" -> "京都市中京区上本能寺前町:488"
func buildSearchAddrWithoutKyotoSt(sa *model.StructuredAddress, afterColon string) string {
	var b strings.Builder
	if sa.City != nil {
		b.WriteString(*sa.City)
	}
	if sa.Ward != nil {
		b.WriteString(*sa.Ward)
	}
	// Skip kyoto_st
	if sa.OazaCho != nil {
		b.WriteString(*sa.OazaCho)
	}
	if sa.Chome != nil {
		b.WriteString(*sa.Chome)
	}
	if sa.Koaza != nil {
		b.WriteString(*sa.Koaza)
	}
	if afterColon != "" {
		b.WriteByte(':')
		b.WriteString(afterColon)
	}
	return b.String()
}

// kyotoStreetCity is the only city whose towns ABR records under street names.
const kyotoStreetCity = "京都市"

// kyotoStreetEnds are the characters a part of a Kyoto street name ends with,
// in the form the search address holds them:
// 上ル and 下ル, 東入 and 西入, 二丁目 (2@), 北側, and 一筋目.
const kyotoStreetEnds = "ル入@側目"

// withoutKyotoStreets returns the readings of searchAddr that take the end of its name as the town
// and leave out the streets written before it, the longest town first.
// It returns nil when searchAddr is not in Kyoto or writes no street.
func (n *Impl) withoutKyotoStreets(searchAddr string) []string {
	if !strings.HasPrefix(searchAddr, kyotoStreetCity) {
		return nil
	}
	cityEnd := n.cityBoundary.Find(searchAddr)
	if cityEnd <= 0 {
		return nil
	}
	// A name after 丁目 is cut off as a number (2@:松ノ木町, 2@:3軒町), so it goes back to the name.
	name, numbers, _ := strings.Cut(searchAddr[cityEnd:], ":")
	if strings.ContainsFunc(numbers, func(r rune) bool { return unicode.Is(unicode.Han, r) }) {
		name, numbers = name+numbers, ""
	}

	var readings []string
	for i, r := range name {
		townStart := i + utf8.RuneLen(r)
		if !strings.ContainsRune(kyotoStreetEnds, r) || townStart == len(name) {
			continue
		}
		reading := searchAddr[:cityEnd] + name[townStart:]
		if numbers != "" {
			reading += ":" + numbers
		}
		readings = append(readings, reading)
	}
	return readings
}

// writtenKyotoTown returns the town at the end of a Kyoto address, looked up without the streets written before it.
// It returns nil when the address names no such town,
// or when the ward has several towns of that name, which only the streets tell apart.
func (n *Impl) writtenKyotoTown(ctx context.Context, searchAddr, pref, normalizedAddr string, category model.Category) (*model.MatchedResult, error) {
	for _, townOnly := range n.withoutKyotoStreets(searchAddr) {
		_, results, err := n.detectBySearchAddr(ctx, townOnly, pref, normalizedAddr, category)
		if err != nil {
			return nil, err
		}
		if len(results) == 0 {
			continue
		}
		name, _, _ := strings.Cut(townOnly, ":")
		several, err := n.severalTownsNamed(ctx, name, pref)
		if err != nil || several {
			return nil, err
		}
		return &results[0], nil
	}
	return nil, nil
}

// severalTownsNamed reports whether more than one town has the normalized name.
func (n *Impl) severalTownsNamed(ctx context.Context, name, pref string) (bool, error) {
	rows, err := n.repo.FindBasicByAddress(ctx, repository.BasicSearchParams{Address: name, PrefCode: pref, Limit: maxJaccardCandidates})
	if err != nil {
		return false, err
	}
	towns := make([]model.MatchedResult, 0, len(rows))
	for i := range rows {
		towns = append(towns, repository.BasicResultToNormalized(&rows[i]))
	}
	return len(towns) > 0 && spansMachiaza(towns), nil
}

// namesAnotherTown reports whether the first of results is in a town other than town.
func namesAnotherTown(results []model.MatchedResult, town *model.MatchedResult) bool {
	if len(results) == 0 {
		return false
	}
	got, want := results[0].StructuredAddress.OazaCho, town.StructuredAddress.OazaCho
	return got != nil && want != nil && *got != *want
}
