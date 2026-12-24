// Package engine suggests Teamfight Tactics compositions.
//
// It works like a chess engine that shows several lines at once: it starts from
// what the player has, adds one champion at a time, keeps the best partial teams,
// and returns a few different results with close alternatives. The first three
// continue the current board, changing a little more each time. The fourth is a
// pivot built around the bench.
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

// TargetSize is how many champions a line should have at each level. The level is
// the number of champions on the board, since the game makes you fill it.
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

// minShopOdds is the lowest chance per shop slot for a cost to be suggested.
const minShopOdds = 0.05

// isReachable tells if a champion can be part of a line: the player has it, on the
// board or the bench, or the shop offers its cost often enough at this level.
//
// Design decision: a cost with less than 5% per slot is not suggested, because a
// plan should not depend on a lucky shop. Once the player has the champion, the
// odds stop mattering and it is used like any other.
//
// Design decision: reachability is a filter, not part of the score. A champion
// that is out of reach is discarded, instead of making a line slightly worse.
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
	return odds >= minShopOdds
}

// lexicographicBetter compares two scores criterion by criterion, and only moves
// to the next one on an exact tie:
//
//  1. Strength: breakpoints actually reached, plus the cost of the champions.
//  2. Kept: how much of the starting core still contributes.
//  3. Synergy: how well the champions fit together.
//
// Algorithm: synergy used to be part of a weighted sum. That let it make up for a
// trait that never activated, and tuning the weights only moved the problem around.
// In a cascade, a lower criterion can never outweigh a higher one. Cost is added
// to traits because both are power a team really has; synergy is only a hint.
func lexicographicBetter(a, b Score) bool {
	if a.Strength != b.Strength {
		return a.Strength > b.Strength
	}
	if a.Kept != b.Kept {
		return a.Kept > b.Kept
	}
	return a.Synergy > b.Synergy
}

// beamWidth is how many partial teams stay alive at each step.
const beamWidth = 10

// team is a composition being built.
type team struct {
	champions []string
	score     Score
}

// sortTeams orders teams from best to worst.
//
// Algorithm: Go iterates maps in random order, so ties would change between runs.
// The last tie-breaker is the list of champions itself: the same input always
// gives the same output.
func sortTeams(teams []team) {
	sort.SliceStable(teams, func(i, j int) bool {
		a, b := teams[i], teams[j]
		if a.score != b.score {
			return lexicographicBetter(a.score, b.score)
		}
		return signature(a.champions) < signature(b.champions)
	})
}

// firstDistinct returns the first max teams, skipping any with the same champions
// as an earlier one.
func firstDistinct(teams []team, max int) []team {
	seen := make(map[string]bool, max)
	var result []team
	for _, t := range teams {
		if len(result) == max {
			break
		}
		sig := signature(t.champions)
		if !seen[sig] {
			seen[sig] = true
			result = append(result, t)
		}
	}
	return result
}

// signature identifies a team by its champions, whatever their order.
func signature(championKeys []string) string {
	sorted := append([]string{}, championKeys...)
	sort.Strings(sorted)
	return strings.Join(sorted, "|")
}

// search holds what stays the same while looking for teams.
type search struct {
	catalog *catalog.Catalog
	level   int
	pool    []string // champions that can be used, sorted by key
}

func newSearch(c *catalog.Catalog, owned Owned, level int) search {
	s := search{catalog: c, level: level}
	for key := range c.Champions {
		if isReachable(c, key, owned, level) {
			s.pool = append(s.pool, key)
		}
	}
	sort.Strings(s.pool)
	return s
}

// extend returns every team that results from adding one champion to t. Only their
// strength is filled in: see keepBest.
func (s search) extend(t team, excluded map[string]bool) []team {
	used := make(map[string]bool, len(t.champions))
	for _, key := range t.champions {
		used[key] = true
	}
	counts := traitCounts(s.catalog, t.champions)
	traits := TraitStrength(s.catalog, t.champions)
	cost := totalCost(s.catalog, t.champions)

	var result []team
	for _, key := range s.pool {
		if used[key] || excluded[key] {
			continue
		}
		gained := 0.0
		for _, trait := range s.catalog.TraitsOf(key) {
			gained += breakpointValue(trait, counts[trait.Key]+1) - breakpointValue(trait, counts[trait.Key])
		}
		result = append(result, team{
			champions: append(append([]string{}, t.champions...), key),
			score:     Score{Strength: strength(traits+gained, cost+costValue(s.catalog, key), s.level)},
		})
	}
	return result
}

// keepBest returns the best beamWidth teams, fully scored and in order.
//
// Algorithm: the criteria after strength only matter between teams that tie, and
// they are the slow part. So teams are first cut by strength alone, and only the
// ones that can still get into the beam are fully scored. The result is the same
// as scoring them all (see TestKeepBestMatchesFullScoring).
func (s search) keepBest(teams []team, core map[string]bool) []team {
	sort.SliceStable(teams, func(i, j int) bool { return teams[i].score.Strength > teams[j].score.Strength })

	seen := make(map[string]bool, beamWidth)
	end := len(teams)
	for i, t := range teams {
		if len(seen) >= beamWidth && t.score.Strength < teams[i-1].score.Strength {
			end = i
			break
		}
		seen[signature(t.champions)] = true
	}

	contenders := teams[:end]
	for i := range contenders {
		contenders[i].score = ComputeScore(s.catalog, contenders[i].champions, core, s.level)
	}
	sortTeams(contenders)
	return firstDistinct(contenders, beamWidth)
}

// grow adds champions to seed up to the target size and returns the best teams
// found, best first.
//
// Algorithm: this is a beam search. A greedy search, which keeps only the best
// team at each step, was tried first and got stuck: a champion that looks best now
// can close the way to a better trait two picks later. Trying every combination
// is not an option either: choosing 8 out of 94 champions gives more than 10^11
// teams. A beam keeps the 10 best partial teams at each step, so a slower start
// can still win. It is a heuristic: it does not guarantee the best possible team.
// See TestGrowFindsOptimumGreedyWouldMiss.
func (s search) grow(seed []string, core, excluded map[string]bool) []team {
	beam := []team{{seed, ComputeScore(s.catalog, seed, core, s.level)}}
	for size := len(seed); size < TargetSize(s.level); size++ {
		var next []team
		for _, t := range beam {
			next = append(next, s.extend(t, excluded)...)
		}
		if len(next) == 0 {
			break
		}
		beam = s.keepBest(next, core)
	}
	return beam
}

// around returns the best teams that keep at least minKept champions of core,
// best first.
//
// Algorithm: it tries every way of choosing which champions of core stay, and
// grows a team from each one. There are few enough to try them all, and that makes
// "change at most N champions" a guarantee instead of a preference.
func (s search) around(core []string, minKept int, excluded map[string]bool) []team {
	core = append([]string{}, core...)
	sort.Strings(core)
	inCore := make(map[string]bool, len(core))
	for _, key := range core {
		inCore[key] = true
	}

	var teams []team
	for mask := 0; mask < 1<<len(core); mask++ {
		var kept []string
		banned := make(map[string]bool, len(excluded)+len(core))
		for key := range excluded {
			banned[key] = true
		}
		for i, key := range core {
			if mask&(1<<i) != 0 {
				kept = append(kept, key)
			} else {
				banned[key] = true
			}
		}
		if len(kept) < minKept || len(kept) > TargetSize(s.level) {
			continue
		}
		teams = append(teams, s.grow(kept, inCore, banned)...)
	}
	sortTeams(teams)
	return firstDistinct(teams, beamWidth)
}

// Variant is a suggested composition. Added and Removed compare it with the
// current board.
type Variant struct {
	Champions []string
	Added     []string
	Removed   []string
	Traits    []ActiveTrait
	Pivot     bool
	Score     Score
	Children  []Variant
}

func newVariant(c *catalog.Catalog, t team, board []string, pivot bool) Variant {
	v := Variant{Champions: t.champions, Traits: ActiveTraits(c, t.champions), Pivot: pivot, Score: t.score}
	v.Added = missingFrom(board, t.champions)
	v.Removed = missingFrom(t.champions, board)
	return v
}

// missingFrom returns the keys that are not in list.
func missingFrom(list, keys []string) []string {
	in := make(map[string]bool, len(list))
	for _, key := range list {
		in[key] = true
	}
	var result []string
	for _, key := range keys {
		if !in[key] {
			result = append(result, key)
		}
	}
	return result
}

// isEquivalent tells if a runner-up is worth showing as an alternative: it must
// tie on strength and on what it keeps. Anything else is a worse option.
func isEquivalent(best, runnerUp Score) bool {
	return best.Strength == runnerUp.Strength && best.Kept == runnerUp.Kept
}

const (
	continuations = 3
	minBoardKept  = 3
	minBenchUsed  = 2
)

// maxChanges is how many champions of the board a continuation may replace.
//
// Design decision: each continuation goes a step further than the last: up to one
// change, then two, then three. At least three champions always stay, so a small
// board is never broken up: at that point there is room to add without removing.
func maxChanges(line, boardSize int) int {
	return max(0, min(line, boardSize-minBoardKept))
}

// GenerateVariants returns up to three compositions that continue the board and,
// if there are at least two champions on the bench, one more that pivots around them. Each has
// at most one alternative.
//
// Design decision: a pivot depends on the bench, not on the board. Champions kept
// on the bench are the ones that make changing direction possible, so the pivot
// must use at least half of them, and never fewer than two. It is free to drop the
// whole board.
//
// Algorithm: a continuation that allows more changes is only shown as such if they
// make the team stronger. Otherwise the main addition of the previous line is
// excluded, to offer a different direction instead of the same one again.
func GenerateVariants(c *catalog.Catalog, brd board.Board, bch board.Bench, level int) []Variant {
	if TargetSize(level) == 0 {
		return nil
	}
	s := newSearch(c, NewOwned(brd, bch), level)
	seen := make(map[string]bool)
	var variants []Variant

	show := func(teams []team, pivot bool) bool {
		if len(teams) == 0 || len(teams[0].champions) == 0 || seen[signature(teams[0].champions)] {
			return false
		}
		best := newVariant(c, teams[0], brd.Champions, pivot)
		seen[signature(best.Champions)] = true
		for _, t := range teams[1:] {
			if !isEquivalent(best.Score, t.score) {
				break
			}
			if sig := signature(t.champions); !seen[sig] {
				seen[sig] = true
				best.Children = []Variant{newVariant(c, t, brd.Champions, pivot)}
				break
			}
		}
		variants = append(variants, best)
		return true
	}

	excluded := make(map[string]bool)
	for line := 1; line <= continuations; line++ {
		minKept := len(brd.Champions) - maxChanges(line, len(brd.Champions))
		teams := s.around(brd.Champions, minKept, excluded)
		if n := len(variants); n > 0 && len(teams) > 0 && teams[0].score.Strength <= variants[n-1].Score.Strength {
			if added := variants[n-1].Added; len(added) > 0 {
				excluded[added[0]] = true
				teams = s.around(brd.Champions, minKept, excluded)
			}
		}
		if !show(teams, false) {
			break
		}
	}

	if size := len(bch.Champions); size >= minBenchUsed {
		minKept := max(minBenchUsed, (size+1)/2)
		show(s.around(bch.Champions, minKept, nil), true)
	}
	return variants
}
