package engine

import (
	"math"
	"sort"

	"github.com/NaisuG/Golden-Team-Buddy/internal/catalog"
)

// Score is the rating of a composition. The fields are compared one by one, never
// added up: see lexicographicBetter.
type Score struct {
	Strength float64 // active traits plus the cost of the champions
	Kept     int     // champions of the starting core that contribute to a trait
	Synergy  float64 // how well the champions fit together
}

// maxCostValue caps how much a champion's cost counts, so that 7-costs, which
// are very hard to get, do not take over every suggestion.
const maxCostValue = 5

// costWeight is how many points each gold of champion cost is worth at a level.
//
// Design decision: a more expensive champion is stronger by itself, and that
// matters more as the match goes on. At a high level, giving up a 4-cost for a
// 1-cost is a bad trade even if it completes a trait, and between two champions
// that activate the same trait the expensive one is better.
//
// Algorithm: the weight grows in a straight line with the level. The slope was
// set by comparing the engine's suggestions with what an experienced player would
// do (see TestExperiencedPlayerJudgment), not with match data.
func costWeight(level int) float64 {
	return 0.13 * float64(level)
}

// strength adds up the two parts of a team's power: its traits and its cost.
//
// Algorithm: decimals carry tiny errors, enough to break a tie between two teams
// that are worth the same. Every score is rounded so that ties are exact.
func strength(traits float64, cost, level int) float64 {
	return roundScore(traits + costWeight(level)*float64(cost))
}

func roundScore(x float64) float64 {
	return math.Round(x*1e9) / 1e9
}

func totalCost(c *catalog.Catalog, championKeys []string) int {
	total := 0
	for _, key := range championKeys {
		total += costValue(c, key)
	}
	return total
}

func costValue(c *catalog.Catalog, championKey string) int {
	return min(c.Champions[championKey].Cost, maxCostValue)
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
//
// Algorithm: it is rounded because adding the same decimals in a different order
// can change the last digits, and the order of the champions should not matter.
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
	return roundScore(total / float64(pairs))
}

// KeptCount counts the champions of core that are in the team and contribute to
// an active trait.
//
// Design decision: only champions that contribute count, so a useless one is not
// kept just because it was already there.
func KeptCount(c *catalog.Catalog, championKeys []string, core map[string]bool) int {
	counts := traitCounts(c, championKeys)
	count := 0
	for _, key := range championKeys {
		if !core[key] {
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

// ComputeScore rates a composition that grew out of core at a given level.
func ComputeScore(c *catalog.Catalog, championKeys []string, core map[string]bool, level int) Score {
	return Score{
		Strength: strength(TraitStrength(c, championKeys), totalCost(c, championKeys), level),
		Kept:     KeptCount(c, championKeys, core),
		Synergy:  AverageSynergy(c, championKeys),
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
