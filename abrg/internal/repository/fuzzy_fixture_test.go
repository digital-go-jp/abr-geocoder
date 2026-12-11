package repository

import (
	"context"
	"testing"
)

// The fuzzy queries call the edit distance function that infra/duckdb registers.
// These tests run them without a cache file.
func TestFuzzyQueries_Fixture(t *testing.T) {
	repo := newFixtureRepo(t)
	ctx := context.Background()

	t.Run("FindBasicByLevenshtein", func(t *testing.T) {
		tests := []struct {
			name       string
			searchAddr string
			want       int
		}{
			{"one kanji differs", "1000代田区紀尾井丁", 1},
			{"every character differs", "あいうえおかきくけこ", 0},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				results, err := repo.FindBasicByLevenshtein(ctx, LevenshteinParams{SearchAddr: tt.searchAddr, PrefCode: "13", Limit: 3})
				if err != nil {
					t.Fatalf("FindBasicByLevenshtein() error = %v", err)
				}
				if len(results) != tt.want {
					t.Fatalf("FindBasicByLevenshtein() returned %d rows, want %d", len(results), tt.want)
				}
				if tt.want > 0 && (results[0].LgCode != fixtureLgCode || results[0].MachiazaID != fixtureMachiazaID) {
					t.Errorf("first row = %s/%s, want %s/%s", results[0].LgCode, results[0].MachiazaID, fixtureLgCode, fixtureMachiazaID)
				}
			})
		}
	})

	t.Run("FindCityRecordFuzzy", func(t *testing.T) {
		result, err := repo.FindCityRecordFuzzy(ctx, CityFuzzyParams{CityPart: "1000代田図", PrefCode: "13", MaxEditDistance: 3})
		if err != nil {
			t.Fatalf("FindCityRecordFuzzy() error = %v", err)
		}
		if result == nil || result.LgCode != fixtureLgCode {
			t.Fatalf("FindCityRecordFuzzy() = %+v, want lg_code %s", result, fixtureLgCode)
		}
		if !result.SoleOneCharApart {
			t.Error("SoleOneCharApart = false, want true")
		}
	})

	t.Run("FindCandidateLgCodes", func(t *testing.T) {
		tests := []struct {
			name     string
			cityPart string
			want     int
		}{
			{"one kanji differs", "1000代田図", 1},
			{"every character differs", "あいうえお", 0},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				codes, err := repo.FindCandidateLgCodes(ctx, CityFuzzyParams{CityPart: tt.cityPart, MaxEditDistance: 3})
				if err != nil {
					t.Fatalf("FindCandidateLgCodes() error = %v", err)
				}
				if len(codes) != tt.want {
					t.Errorf("FindCandidateLgCodes() = %v, want %d codes", codes, tt.want)
				}
			})
		}
	})
}
