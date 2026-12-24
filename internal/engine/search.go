// Package engine suggests Teamfight Tactics compositions.
//
// It works like a chess engine that shows several lines at once: it starts from
// an empty team, adds one champion at a time, keeps the best partial teams, and
// returns up to three different results with close alternatives.
//
//   - odds.go: which champions the shop can offer at each level.
//   - scoring.go: how good a team is.
//   - synergy.go: how well two champions fit, used to break ties.
//   - search.go: how teams are built and which ones are shown.
//
// Comments marked "Algorithm" explain how a technique works and why it was used;
// this part was developed with the help of AI. Comments marked "Design decision"
// record my choices about how the tool should behave, based on how the game is
// played.
package engine

import (
	"sort"
	"strings"

	"github.com/NaisuG/Golden-Team-Buddy/internal/board"
	"github.com/NaisuG/Golden-Team-Buddy/internal/catalog"
)

// TargetSize is how many champions a line should have at each level.
//
// Design decision: it aims past the current level, because the point of a plan is
// where to go next, not only what fits today.
func TargetSize(level int) int {
	switch {
	case level == 0:
		return 0
	case level <= 5:
		return 6
	case level <= 7:
		return 8
	case level == 8:
		return 9
	default:
		return 10
	}
}

type candidateScore struct {
	key   string
	score Score
}

// isReachable tells if a champion can be part of a line: the player has it, or
// the shop can offer it at this level.
//
// Design decision: reachability is a filter, not part of the score. A champion
// that cannot appear is discarded, instead of making a line slightly worse.
//
// Design decision: every champion is treated as unlocked. Set 19 hides some until
// a condition is met during the match, and GTB does not model match state.
func isReachable(c *catalog.Catalog, key string, owned Owned, level int) bool {
	if owned.Has(key) {
		return true
	}
	champ, ok := c.Champions[key]
	if !ok {
		return false
	}
	odds, ok := OddsOf(level, champ.Cost)
	if !ok {
		return true
	}
	return odds > 0
}

// lexicographicBetter compares two scores criterion by criterion, and only moves
// to the next one on an exact tie:
//
//  1. TraitStrength: breakpoints actually reached.
//  2. BoardCount: how much of the current board is kept.
//  3. Synergy: how well the champions fit together.
//
// Algorithm: a weighted sum was tried first. It let a high synergy make up for a
// trait that never activated, and tuning the weights only moved the problem around.
// In a cascade, a lower criterion can never outweigh a higher one.
func lexicographicBetter(a, b Score) bool {
	if a.TraitStrength != b.TraitStrength {
		return a.TraitStrength > b.TraitStrength
	}
	if a.BoardCount != b.BoardCount {
		return a.BoardCount > b.BoardCount
	}
	return a.Synergy > b.Synergy
}

// rankedCandidates scores every champion that could extend line, best first.
//
// Algorithm: Go iterates maps in random order, so ties would change between runs.
// Sorting the keys first and then sorting stably makes ties resolve by key: the
// same input always gives the same output.
func rankedCandidates(c *catalog.Catalog, line []string, owned Owned, level int, excluded map[string]bool) []candidateScore {
	used := make(map[string]bool, len(line))
	for _, key := range line {
		used[key] = true
	}
	for key := range excluded {
		used[key] = true
	}

	keys := make([]string, 0, len(c.Champions))
	for key := range c.Champions {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	var results []candidateScore
	for _, key := range keys {
		if used[key] {
			continue
		}
		if !isReachable(c, key, owned, level) {
			continue
		}
		candidate := append(append([]string{}, line...), key)
		results = append(results, candidateScore{key: key, score: ComputeScore(c, candidate, owned)})
	}

	sort.SliceStable(results, func(i, j int) bool {
		return lexicographicBetter(results[i].score, results[j].score)
	})

	return results
}

// Variant is a suggested composition, with its equivalent alternatives.
type Variant struct {
	Champions []string
	Traits    []ActiveTrait
	Score     Score
	Children  []Variant
}

// beamWidth is how many partial teams stay alive at each step.
const beamWidth = 10

type beamEntry struct {
	line  []string
	score Score
}

// dedupeBeam drops teams with the same champions added in a different order, so
// they do not fill the beam with copies of one team.
func dedupeBeam(entries []beamEntry) []beamEntry {
	seen := make(map[string]bool, len(entries))
	result := make([]beamEntry, 0, len(entries))
	for _, e := range entries {
		sig := signature(e.line)
		if seen[sig] {
			continue
		}
		seen[sig] = true
		result = append(result, e)
	}
	return result
}

// buildLines grows teams from seed up to the target size and returns the best
// ones found, best first.
//
// Algorithm: this is a beam search. A greedy search, which keeps only the best
// team at each step, was tried first and got stuck: a champion that looks best now
// can close the way to a better trait two picks later. Trying every combination
// is not an option either: choosing 8 out of 94 champions gives more than 10^11
// teams. A beam keeps the 10 best partial teams at each step, so a slower start
// can still win. It is a heuristic: it does not guarantee the best possible team.
// See TestBuildLinesFindsOptimumGreedyWouldMiss.
func buildLines(c *catalog.Catalog, seed []string, owned Owned, level int, excluded map[string]bool) []Variant {
	target := TargetSize(level)
	seedLine := append([]string{}, seed...)

	beam := []beamEntry{{
		line:  seedLine,
		score: ComputeScore(c, seedLine, owned),
	}}

	for len(beam[0].line) < target {
		var next []beamEntry
		for _, entry := range beam {
			for _, cand := range rankedCandidates(c, entry.line, owned, level, excluded) {
				extended := append(append([]string{}, entry.line...), cand.key)
				next = append(next, beamEntry{line: extended, score: cand.score})
			}
		}
		if len(next) == 0 {
			break
		}

		sort.SliceStable(next, func(i, j int) bool {
			return lexicographicBetter(next[i].score, next[j].score)
		})
		next = dedupeBeam(next)
		if len(next) > beamWidth {
			next = next[:beamWidth]
		}
		beam = next
	}

	variants := make([]Variant, len(beam))
	for i, entry := range beam {
		variants[i] = Variant{Champions: entry.line, Traits: ActiveTraits(c, entry.line), Score: entry.score}
	}
	return variants
}

// signature identifies a team by its champions, whatever their order.
func signature(championKeys []string) string {
	sorted := append([]string{}, championKeys...)
	sort.Strings(sorted)
	return strings.Join(sorted, "|")
}

// showSubVariant tells if a runner-up is worth showing as an alternative: it must
// tie on trait strength and on what it keeps from the board. Anything else is a
// worse option, not an equivalent one.
func showSubVariant(best, runnerUp Score) bool {
	return best.TraitStrength == runnerUp.TraitStrength && best.BoardCount == runnerUp.BoardCount
}

// GenerateVariants returns up to three different compositions, each with at most
// one alternative.
//
// Design decision: owned champions are not forced into the result. They compete
// for a slot like any other, so the engine can suggest benching one of them.
//
// Algorithm: to get different lines, the first champion of each result is excluded
// from the next searches. The alternative comes from the same beam, so a tie that
// only shows up several picks in is still found.
func GenerateVariants(c *catalog.Catalog, brd board.Board, bch board.Bench, level int) []Variant {
	owned := NewOwned(brd, bch)

	var variants []Variant
	excluded := make(map[string]bool)
	seen := make(map[string]bool)

	for i := 0; i < 3; i++ {
		lines := buildLines(c, nil, owned, level, excluded)
		if len(lines) == 0 {
			break
		}

		best := lines[0]
		if len(best.Champions) == 0 {
			break
		}

		if seen[signature(best.Champions)] {
			excluded[best.Champions[0]] = true
			continue
		}
		seen[signature(best.Champions)] = true
		excluded[best.Champions[0]] = true

		for _, alt := range lines[1:] {
			if !showSubVariant(best.Score, alt.Score) {
				break
			}
			if seen[signature(alt.Champions)] {
				continue
			}
			seen[signature(alt.Champions)] = true
			best.Children = []Variant{alt}
			break
		}

		variants = append(variants, best)
	}

	return variants
}
