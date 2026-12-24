package engine

import (
	"sort"

	"github.com/NaisuG/Golden-Team-Buddy/internal/catalog"
)

// Summary describes the current board: its level, the progress of its traits and
// what the shop offers.
type Summary struct {
	Level    int
	Traits   []TraitProgress
	ShopOdds []CostOdds
}

// TraitProgress is how far a team is into a trait, whether it is active or not.
type TraitProgress struct {
	Key         string
	Name        string
	ImageURL    string
	Count       int
	Style       string // style of the breakpoint reached, empty if none
	Breakpoints []int
}

// CostOdds is the chance per shop slot of a cost. Suggested tells if GTB
// recommends champions of that cost at this level (see minShopOdds).
type CostOdds struct {
	Cost      int
	Odds      float64
	Suggested bool
}

// styleRank orders the styles from least to most valuable.
var styleRank = map[string]int{"bronze": 1, "silver": 2, "unique": 3, "gold": 4, "chromatic": 5}

// Summarize describes a board. Its level is the number of champions on it.
func Summarize(c *catalog.Catalog, championKeys []string) Summary {
	level := len(championKeys)
	return Summary{
		Level:    level,
		Traits:   traitProgress(c, championKeys),
		ShopOdds: shopOdds(level),
	}
}

// traitProgress lists every trait with at least one champion: active ones first,
// from the best style to the worst, and then the rest by count.
func traitProgress(c *catalog.Catalog, championKeys []string) []TraitProgress {
	progress := []TraitProgress{}
	for key, count := range traitCounts(c, championKeys) {
		trait := c.Traits[key]
		p := TraitProgress{Key: key, Name: trait.Name, ImageURL: trait.ImageURL, Count: count}
		for _, bp := range trait.Breakpoints {
			p.Breakpoints = append(p.Breakpoints, bp.Min)
			if count >= bp.Min {
				p.Style = bp.Style
			}
		}
		progress = append(progress, p)
	}
	sort.Slice(progress, func(i, j int) bool {
		a, b := progress[i], progress[j]
		if styleRank[a.Style] != styleRank[b.Style] {
			return styleRank[a.Style] > styleRank[b.Style]
		}
		if a.Count != b.Count {
			return a.Count > b.Count
		}
		return a.Name < b.Name
	})
	return progress
}

func shopOdds(level int) []CostOdds {
	odds := []CostOdds{}
	for cost := 1; cost <= 5; cost++ {
		if p, ok := OddsOf(level, cost); ok {
			odds = append(odds, CostOdds{Cost: cost, Odds: p, Suggested: p >= minShopOdds})
		}
	}
	return odds
}
