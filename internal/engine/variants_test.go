package engine

import (
	"reflect"
	"slices"
	"testing"

	"github.com/NaisuG/Golden-Team-Buddy/internal/board"
	"github.com/NaisuG/Golden-Team-Buddy/internal/catalog"
)

// These tests run the whole engine with the real catalog.

var (
	rockBoard   = []string{"DA_Olaf19", "DA_Varus19", "DA_Camille19", "DA_Swain19", "DA_Locke19", "DA_Yorick19", "DA_Gnar19"}
	sampleBench = []string{"DA_Zeri19", "DA_Kayle19", "DA_Ashe19", "DA_Jax19"}
)

func loadSet19(t *testing.T) *catalog.Catalog {
	t.Helper()
	c, err := catalog.LoadEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	if c.Set != 19 {
		t.Skipf("written for set 19, the catalog has set %d", c.Set)
	}
	return c
}

func generate(c *catalog.Catalog, brd, bch []string) []Variant {
	return GenerateVariants(c, board.Board{Champions: brd}, board.Bench{Champions: bch}, len(brd))
}

func TestSameInputGivesSameOutput(t *testing.T) {
	c := loadSet19(t)
	want := generate(c, rockBoard, sampleBench)
	for i := 0; i < 10; i++ {
		// Loading the catalog again gives maps with a different iteration order.
		if got := generate(loadSet19(t), rockBoard, sampleBench); !reflect.DeepEqual(got, want) {
			t.Fatalf("run %d gave a different result:\n%+v\nwant:\n%+v", i, got, want)
		}
	}
}

func TestBoardOrderDoesNotMatter(t *testing.T) {
	c := loadSet19(t)
	reversed := append([]string{}, rockBoard...)
	slices.Reverse(reversed)

	want, got := generate(c, rockBoard, sampleBench), generate(c, reversed, sampleBench)
	if len(got) != len(want) {
		t.Fatalf("got %d variants, want %d", len(got), len(want))
	}
	for i := range want {
		if !reflect.DeepEqual(got[i].Champions, want[i].Champions) {
			t.Errorf("variant %d changes with the order of the board: %v, want %v", i+1, got[i].Champions, want[i].Champions)
		}
	}
}

func TestContinuationsRespectTheChangeLimit(t *testing.T) {
	c := loadSet19(t)
	for size := 1; size <= len(rockBoard); size++ {
		for i, v := range generate(c, rockBoard[:size], nil) {
			limit := maxChanges(i+1, size)
			for _, shown := range append([]Variant{v}, v.Children...) {
				if len(shown.Removed) > limit {
					t.Errorf("board of %d, variant %d removes %v, the limit is %d", size, i+1, shown.Removed, limit)
				}
			}
		}
	}
}

func TestSmallBoardsAreNeverBrokenUp(t *testing.T) {
	for size := 0; size <= minBoardKept; size++ {
		if got := maxChanges(continuations, size); got != 0 {
			t.Errorf("maxChanges with a board of %d = %d, want 0", size, got)
		}
	}
}

func TestPivotNeedsABench(t *testing.T) {
	c := loadSet19(t)
	for size := 0; size <= len(sampleBench); size++ {
		bench := sampleBench[:size]
		pivots := 0
		for _, v := range generate(c, rockBoard, bench) {
			if !v.Pivot {
				continue
			}
			pivots++
			used := 0
			for _, key := range bench {
				if slices.Contains(v.Champions, key) {
					used++
				}
			}
			if used < minBenchUsed || used*2 < size {
				t.Errorf("bench of %d: the pivot only uses %d of it", size, used)
			}
		}
		if want := size >= minBenchUsed; (pivots == 1) != want {
			t.Errorf("bench of %d: got %d pivots, want one: %v", size, pivots, want)
		}
	}
}

// TestExperiencedPlayerJudgment records what an experienced player would do with
// this board. The weight of cost was set to agree with it.
func TestExperiencedPlayerJudgment(t *testing.T) {
	c := loadSet19(t)

	s := newSearch(c, NewOwned(board.Board{Champions: rockBoard}, board.Bench{}), 7)
	zeri, ziggs := append(slices.Clone(rockBoard), "DA_Zeri19"), append(slices.Clone(rockBoard), "DA_Ziggs19")
	if a, b := ComputeScore(c, zeri, nil, s.level), ComputeScore(c, ziggs, nil, s.level); !lexicographicBetter(a, b) {
		t.Errorf("with room for one more, Zeri (%+v) should beat Ziggs (%+v): same trait, higher cost", a, b)
	}

	for name, bench := range map[string][]string{"no bench": nil, "bench": sampleBench} {
		variants := generate(c, rockBoard, bench)
		if len(variants) < 2 {
			t.Fatalf("%s: got %d variants, want at least 2", name, len(variants))
		}
		two := variants[1]
		if slices.Contains(two.Removed, "DA_Yorick19") {
			t.Errorf("%s: two changes should keep Yorick (4): out %v, in %v", name, two.Removed, two.Added)
		}
		if !slices.Contains(two.Removed, "DA_Gnar19") {
			t.Errorf("%s: Gnar (1) should be among the first to go, got %v", name, two.Removed)
		}
		if slices.Contains(two.Added, "DA_Ziggs19") {
			t.Errorf("%s: two changes should not bring in Ziggs (1), got %v", name, two.Added)
		}
	}

	one := generate(c, rockBoard, sampleBench)[0]
	if want := []string{"DA_Kayle19", "DA_Zeri19"}; !sameChampions(one.Added, want) {
		t.Errorf("with Zeri (5) and Kayle (4) on the bench, one change should bring in both, got %v", one.Added)
	}
}

func TestSuggestionsRespectShopOdds(t *testing.T) {
	c := loadSet19(t)
	for _, v := range generate(c, rockBoard, sampleBench) {
		for _, shown := range append([]Variant{v}, v.Children...) {
			for _, key := range shown.Added {
				odds, _ := OddsOf(len(rockBoard), c.Champions[key].Cost)
				if odds < minShopOdds && !slices.Contains(sampleBench, key) {
					t.Errorf("%s is suggested at level %d with odds of %v", key, len(rockBoard), odds)
				}
			}
		}
	}
}

func sameChampions(a, b []string) bool {
	return signature(a) == signature(b)
}

func TestKeepBestMatchesFullScoring(t *testing.T) {
	c := loadSet19(t)
	s := newSearch(c, Owned{}, 7)
	core := map[string]bool{"DA_Olaf19": true, "DA_Locke19": true}

	for size := 0; size < len(rockBoard); size++ {
		start := team{champions: rockBoard[:size]}
		full := s.extend(start, nil)
		for i := range full {
			score := ComputeScore(c, full[i].champions, core, s.level)
			if full[i].score.Strength != score.Strength {
				t.Fatalf("extend gives strength %v to %v, want %v", full[i].score.Strength, full[i].champions, score.Strength)
			}
			full[i].score = score
		}
		sortTeams(full)
		want := firstDistinct(full, beamWidth)

		if got := s.keepBest(s.extend(start, nil), core); !reflect.DeepEqual(got, want) {
			t.Errorf("from %d champions, keepBest gave %v, want %v", size, got, want)
		}
	}
}
