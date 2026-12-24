package engine

import (
	"reflect"
	"testing"
)

func TestSummarizeSortsActiveTraitsFirst(t *testing.T) {
	c := loadSet19(t)
	s := Summarize(c, rockBoard)

	if s.Level != len(rockBoard) {
		t.Errorf("Level = %d, want %d", s.Level, len(rockBoard))
	}

	want := []TraitProgress{
		{Name: "Rock", Count: 5, Style: "silver"},
		{Name: "Pentakill", Count: 3, Style: "bronze"},
		{Name: "Juggernaut", Count: 2, Style: "bronze"},
	}
	for i, w := range want {
		if got := s.Traits[i]; got.Name != w.Name || got.Count != w.Count || got.Style != w.Style {
			t.Errorf("trait %d = %d %s (%s), want %d %s (%s)", i, got.Count, got.Name, got.Style, w.Count, w.Name, w.Style)
		}
	}
	for _, trait := range s.Traits[len(want):] {
		if trait.Style != "" {
			t.Errorf("%s is active but comes after the inactive ones", trait.Name)
		}
	}
}

func TestSummarizeIsDeterministic(t *testing.T) {
	want := Summarize(loadSet19(t), rockBoard)
	for i := 0; i < 50; i++ {
		if got := Summarize(loadSet19(t), rockBoard); !reflect.DeepEqual(got, want) {
			t.Fatalf("run %d gave a different summary", i)
		}
	}
}

func TestShopOddsMarkSuggestedCosts(t *testing.T) {
	for _, o := range shopOdds(7) {
		if want := o.Cost <= 4; o.Suggested != want {
			t.Errorf("level 7, cost %d: Suggested = %v, want %v", o.Cost, o.Suggested, want)
		}
	}
	if got := shopOdds(0); len(got) != 0 {
		t.Errorf("an empty board should have no shop odds, got %v", got)
	}
}
