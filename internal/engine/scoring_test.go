package engine

import (
	"testing"

	"github.com/NaisuG/Golden-Team-Buddy/internal/catalog"
)

func buildTestCatalog() *catalog.Catalog {
	c := catalog.New()
	c.Traits["Anima"] = catalog.Trait{
		Key:  "Anima",
		Name: "Anima",
		Breakpoints: []catalog.Breakpoint{
			{Style: "bronze", Min: 3},
			{Style: "gold", Min: 5},
		},
	}
	c.Champions["Illaoi"] = catalog.Champion{Key: "Illaoi", Traits: []string{"Anima"}}
	c.Champions["Jinx"] = catalog.Champion{Key: "Jinx", Traits: []string{"Anima"}}
	c.Champions["Briar"] = catalog.Champion{Key: "Briar", Traits: []string{"Anima"}}
	c.Champions["Aurora"] = catalog.Champion{Key: "Aurora", Traits: []string{"Anima"}}
	c.Champions["Meepsie"] = catalog.Champion{Key: "Meepsie", Traits: []string{"Anima"}}
	return c
}

func TestTraitStrengthBreakpoints(t *testing.T) {
	c := buildTestCatalog()

	cases := []struct {
		name     string
		team     []string
		expected float64
	}{
		{name: "2 Anima, nothing active", team: []string{"Illaoi", "Jinx"}, expected: 0},
		{name: "3 Anima, bronze (tier 1)", team: []string{"Illaoi", "Jinx", "Briar"}, expected: 1},
		{name: "5 Anima, gold (tier 2)", team: []string{"Illaoi", "Jinx", "Briar", "Aurora", "Meepsie"}, expected: 4},
	}

	for _, tc := range cases {
		got := TraitStrength(c, tc.team)
		if got != tc.expected {
			t.Errorf("%s: TraitStrength() = %v, want %v", tc.name, got, tc.expected)
		}
	}
}

func TestAverageSynergy(t *testing.T) {
	c := buildTestCatalog()

	cases := []struct {
		name     string
		team     []string
		expected float64
	}{
		{name: "fewer than 2 champions", team: []string{"Illaoi"}, expected: 0},
		{name: "all share Anima", team: []string{"Illaoi", "Jinx", "Briar"}, expected: 1},
	}

	for _, tc := range cases {
		got := AverageSynergy(c, tc.team)
		if !floatsEqual(got, tc.expected) {
			t.Errorf("%s: AverageSynergy() = %v, want %v", tc.name, got, tc.expected)
		}
	}
}

func TestComputeScoreStrongerBeatsWeaker(t *testing.T) {
	c := buildTestCatalog()

	weak := ComputeScore(c, []string{"Illaoi", "Jinx"}, Owned{})
	strong := ComputeScore(c, []string{"Illaoi", "Jinx", "Briar", "Aurora", "Meepsie"}, Owned{})

	if !lexicographicBetter(strong, weak) {
		t.Errorf("a team of 5 Anima (%+v) should beat one of 2 (%+v)", strong, weak)
	}
}

func TestActiveTraits(t *testing.T) {
	c := buildTestCatalog()

	if got := ActiveTraits(c, []string{"Illaoi", "Jinx"}); len(got) != 0 {
		t.Errorf("2 Anima should activate no traits, got %v", got)
	}

	got := ActiveTraits(c, []string{"Illaoi", "Jinx", "Briar", "Aurora", "Meepsie"})
	want := ActiveTrait{Name: "Anima", Count: 5, Style: "gold"}
	if len(got) != 1 || got[0] != want {
		t.Errorf("ActiveTraits() = %v, want [%v]", got, want)
	}
}
