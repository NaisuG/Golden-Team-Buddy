package engine

import (
	"sort"

	"github.com/NaisuG/Golden-Team-Buddy/internal/catalog"
)

// Score is the rating of a composition, one field per criterion. The fields are
// never added up: see lexicographicBetter.
type Score struct {
	TraitStrength float64
	BoardCount    int
	Synergy       float64
}

func traitCounts(c *catalog.Catalog, championKeys []string) map[string]int {
	counts := make(map[string]int)
	for _, key := range championKeys {
		for _, trait := range c.TraitsOf(key) {
			counts[trait.Key]++
		}
	}
	return counts
}

// TraitStrength adds up the value of every breakpoint a composition reaches.
func TraitStrength(c *catalog.Catalog, championKeys []string) float64 {
	var total float64
	for traitKey, count := range traitCounts(c, championKeys) {
		total += breakpointValue(c.Traits[traitKey], count)
	}
	return total
}

// breakpointValue scores the highest breakpoint reached by count champions.
//
// Design decision: traits are all or nothing, as in the game. Two champions of a
// trait that needs three are worth zero, not two thirds. An earlier version gave
// partial credit and recommended boards full of half-finished traits.
//
// Algorithm: the value is the tier squared (1, 4, 9...), so taking one trait
// further beats opening several at their first tier. The curve is a starting
// point, not calibrated with match data. Known limit: it looks at the position
// of the breakpoint, not at its color, so traits with many tiers score higher.
func breakpointValue(trait catalog.Trait, count int) float64 {
	var value float64
	for i, bp := range trait.Breakpoints {
		if count >= bp.Min {
			tier := float64(i + 1)
			value = tier * tier
		}
	}
	return value
}

// AverageSynergy is the mean Synergy over every pair of champions.
func AverageSynergy(c *catalog.Catalog, championKeys []string) float64 {
	if len(championKeys) < 2 {
		return 0
	}

	vectors := make([]Vector, len(championKeys))
	for i, key := range championKeys {
		vectors[i] = ChampionVector(c, key)
	}

	var total float64
	var pairs int
	for i := 0; i < len(vectors); i++ {
		for j := i + 1; j < len(vectors); j++ {
			total += Synergy(vectors[i], vectors[j])
			pairs++
		}
	}
	return total / float64(pairs)
}

// BoardCount counts the champions already on the board that contribute to an
// active trait.
//
// Design decision: what the player has built should carry weight without
// blocking a pivot. Only champions that contribute count, so a useless one is not
// kept just because it is there. The bench gets no preference: it is owned, but
// the player has not committed to it.
func BoardCount(c *catalog.Catalog, championKeys []string, onBoard map[string]bool) int {
	counts := traitCounts(c, championKeys)
	count := 0
	for _, key := range championKeys {
		if !onBoard[key] {
			continue
		}
		for _, trait := range c.TraitsOf(key) {
			if breakpointValue(trait, counts[trait.Key]) > 0 {
				count++
				break
			}
		}
	}
	return count
}

// ComputeScore rates a composition on every criterion.
func ComputeScore(c *catalog.Catalog, championKeys []string, owned Owned) Score {
	return Score{
		TraitStrength: TraitStrength(c, championKeys),
		BoardCount:    BoardCount(c, championKeys, owned.Board),
		Synergy:       AverageSynergy(c, championKeys),
	}
}

// ActiveTrait is a trait that reached at least its first breakpoint.
type ActiveTrait struct {
	Name  string
	Count int
	Style string
}

// ActiveTraits lists the active traits of a composition, largest first.
func ActiveTraits(c *catalog.Catalog, championKeys []string) []ActiveTrait {
	var active []ActiveTrait
	for traitKey, count := range traitCounts(c, championKeys) {
		trait := c.Traits[traitKey]
		style := ""
		for _, bp := range trait.Breakpoints {
			if count >= bp.Min {
				style = bp.Style
			}
		}
		if style == "" {
			continue
		}
		active = append(active, ActiveTrait{Name: trait.Name, Count: count, Style: style})
	}
	sort.Slice(active, func(i, j int) bool {
		if active[i].Count != active[j].Count {
			return active[i].Count > active[j].Count
		}
		return active[i].Name < active[j].Name
	})
	return active
}
