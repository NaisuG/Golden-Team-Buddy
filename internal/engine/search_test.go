package engine

import (
	"testing"

	"github.com/NaisuG/Golden-Team-Buddy/internal/board"
	"github.com/NaisuG/Golden-Team-Buddy/internal/catalog"
)

// bestAddition returns the strongest way of adding one champion to line.
func bestAddition(t *testing.T, c *catalog.Catalog, line []string) (string, Score) {
	t.Helper()
	s := newSearch(c, Owned{}, 5)
	start := team{line, ComputeScore(c, line, nil, 5)}
	best := s.keepBest(s.extend(start, nil), nil)
	if len(best) == 0 {
		t.Fatal("there is no champion to add")
	}
	return best[0].champions[len(line)], best[0].score
}

func TestTargetSize(t *testing.T) {
	cases := map[int]int{
		0: 0, 1: 6, 5: 6, 6: 8, 7: 8, 8: 9, 9: 10, 10: 10,
	}
	for level, want := range cases {
		if got := TargetSize(level); got != want {
			t.Errorf("TargetSize(%d) = %d, want %d", level, got, want)
		}
	}
}

func TestOwnedChampionsAreAlwaysReachable(t *testing.T) {
	c := catalog.New()
	c.Champions["Pricey"] = catalog.Champion{Key: "Pricey", Cost: 5}

	if isReachable(c, "Pricey", Owned{}, 1) {
		t.Error("Pricey (cost 5) should not be reachable at level 1 when not owned")
	}
	for name, owned := range map[string]Owned{
		"board": {Board: map[string]bool{"Pricey": true}},
		"bench": {Bench: map[string]bool{"Pricey": true}},
	} {
		if !isReachable(c, "Pricey", owned, 1) {
			t.Errorf("Pricey should be reachable when it is on the %s, whatever its cost", name)
		}
	}
}

func TestIsReachableNeedsEnoughOdds(t *testing.T) {
	c := catalog.New()
	c.Champions["Four"] = catalog.Champion{Key: "Four", Cost: 4}
	c.Champions["Five"] = catalog.Champion{Key: "Five", Cost: 5}
	c.Champions["Seven"] = catalog.Champion{Key: "Seven", Cost: 7}

	// The first level where the shop offers each cost at 5% or more. 7-costs
	// share the odds of 5-costs.
	for key, from := range map[string]int{"Four": 6, "Five": 9, "Seven": 9} {
		for level := 1; level <= 10; level++ {
			if got, want := isReachable(c, key, Owned{}, level), level >= from; got != want {
				t.Errorf("%s at level %d: isReachable = %v, want %v", key, level, got, want)
			}
		}
	}
}

func TestShopOddsAddUpToOne(t *testing.T) {
	for level, byCost := range ShopOddsByLevel {
		sum := 0.0
		for _, p := range byCost {
			sum += p
		}
		if sum < 0.999 || sum > 1.001 {
			t.Errorf("level %d: odds add up to %v", level, sum)
		}
	}
}

func TestExtendPicksDoubleBreakpoint(t *testing.T) {
	c := catalog.New()
	c.Traits["X"] = catalog.Trait{Key: "X", Breakpoints: []catalog.Breakpoint{{Style: "bronze", Min: 2}}}
	c.Traits["Y"] = catalog.Trait{Key: "Y", Breakpoints: []catalog.Breakpoint{{Style: "bronze", Min: 1}}}

	c.Champions["A"] = catalog.Champion{Key: "A", Traits: []string{"X"}}
	c.Champions["B"] = catalog.Champion{Key: "B", Traits: []string{"X", "Y"}}
	c.Champions["C"] = catalog.Champion{Key: "C", Traits: []string{"X"}}

	got, score := bestAddition(t, c, []string{"A"})

	if got != "B" {
		t.Errorf("best candidate = %q, want %q", got, "B")
	}
	if score.Strength <= 1 {
		t.Errorf("strength after adding %q = %v, want more than 1", got, score.Strength)
	}
}

func TestBreakpointCrossingBeatsRedundantStacking(t *testing.T) {
	c := catalog.New()
	c.Traits["Shared"] = catalog.Trait{Key: "Shared", Breakpoints: []catalog.Breakpoint{{Style: "bronze", Min: 2}, {Style: "silver", Min: 4}}}
	c.Traits["Fresh"] = catalog.Trait{Key: "Fresh", Breakpoints: []catalog.Breakpoint{{Style: "bronze", Min: 1}}}

	c.Champions["Base1"] = catalog.Champion{Key: "Base1", Traits: []string{"Shared"}}
	c.Champions["Base2"] = catalog.Champion{Key: "Base2", Traits: []string{"Shared"}}
	c.Champions["Redundant"] = catalog.Champion{Key: "Redundant", Traits: []string{"Shared"}}
	c.Champions["Fresh1"] = catalog.Champion{Key: "Fresh1", Traits: []string{"Fresh"}}

	got, _ := bestAddition(t, c, []string{"Base1", "Base2"})

	if got != "Fresh1" {
		t.Errorf("best candidate = %q, want %q", got, "Fresh1")
	}
}

func TestPushingToNextTierBeatsStartingTwoNewTraits(t *testing.T) {
	c := catalog.New()
	c.Traits["Active"] = catalog.Trait{Key: "Active", Breakpoints: []catalog.Breakpoint{{Style: "bronze", Min: 2}, {Style: "silver", Min: 4}}}
	c.Traits["New1"] = catalog.Trait{Key: "New1", Breakpoints: []catalog.Breakpoint{{Style: "bronze", Min: 2}}}
	c.Traits["New2"] = catalog.Trait{Key: "New2", Breakpoints: []catalog.Breakpoint{{Style: "bronze", Min: 2}}}

	c.Champions["Base1"] = catalog.Champion{Key: "Base1", Traits: []string{"Active"}}
	c.Champions["Base2"] = catalog.Champion{Key: "Base2", Traits: []string{"Active"}}
	c.Champions["ActivePush1"] = catalog.Champion{Key: "ActivePush1", Traits: []string{"Active"}}
	c.Champions["ActivePush2"] = catalog.Champion{Key: "ActivePush2", Traits: []string{"Active"}}
	c.Champions["NewStart1"] = catalog.Champion{Key: "NewStart1", Traits: []string{"New1"}}
	c.Champions["NewStart2"] = catalog.Champion{Key: "NewStart2", Traits: []string{"New2"}}

	pushScore := ComputeScore(c, []string{"Base1", "Base2", "ActivePush1", "ActivePush2"}, nil, 5)
	startScore := ComputeScore(c, []string{"Base1", "Base2", "NewStart1", "NewStart2"}, nil, 5)

	if pushScore.Strength <= startScore.Strength {
		t.Errorf("reaching silver (strength=%v) should beat opening two incomplete traits (strength=%v)",
			pushScore.Strength, startScore.Strength)
	}
}

func TestGrowLevelZeroAddsNothing(t *testing.T) {
	c := catalog.New()
	c.Champions["A"] = catalog.Champion{Key: "A"}

	result := newSearch(c, Owned{}, 0).grow(nil, nil, nil)[0]

	if len(result.champions) != 0 {
		t.Errorf("at level 0 (target 0) grow added %d champions, want 0", len(result.champions))
	}
}

func TestGrowReachesTargetSize(t *testing.T) {
	c := catalog.New()
	c.Traits["X"] = catalog.Trait{Key: "X", Breakpoints: []catalog.Breakpoint{{Style: "bronze", Min: 2}}}
	names := []string{"A", "B", "C", "D", "E", "F", "G", "H"}
	for _, n := range names {
		c.Champions[n] = catalog.Champion{Key: n, Traits: []string{"X"}}
	}

	result := newSearch(c, Owned{}, 1).grow(nil, nil, nil)[0]

	want := TargetSize(1)
	if len(result.champions) != want {
		t.Errorf("grow at level 1 returned %d champions, want %d", len(result.champions), want)
	}
}

func TestGenerateVariantsDoesNotForceUselessBenchMember(t *testing.T) {
	c := catalog.New()
	c.Traits["X"] = catalog.Trait{Key: "X", Breakpoints: []catalog.Breakpoint{{Style: "bronze", Min: 1}}}
	c.Champions["Useless"] = catalog.Champion{Key: "Useless"}
	names := []string{"A", "B", "C", "D", "E", "F", "G", "H"}
	for _, n := range names {
		c.Champions[n] = catalog.Champion{Key: n, Traits: []string{"X"}}
	}

	bench := board.Bench{Champions: []string{"Useless"}}
	variants := GenerateVariants(c, board.Board{}, bench, 1)

	if len(variants) == 0 {
		t.Fatal("GenerateVariants returned no variants")
	}
	for _, champ := range variants[0].Champions {
		if champ == "Useless" {
			t.Error("GenerateVariants took Useless from the bench although it contributes nothing")
		}
	}
}

func TestGenerateVariantsCanDropAWeakBoardMember(t *testing.T) {
	c := catalog.New()
	c.Traits["X"] = catalog.Trait{Key: "X", Breakpoints: []catalog.Breakpoint{{Style: "bronze", Min: 1}}}
	c.Champions["Useless"] = catalog.Champion{Key: "Useless"}
	names := []string{"A", "B", "C", "D", "E", "F", "G", "H"}
	for _, n := range names {
		c.Champions[n] = catalog.Champion{Key: n, Traits: []string{"X"}}
	}

	brd := board.Board{Champions: []string{"A", "B", "C", "Useless"}}
	variants := GenerateVariants(c, brd, board.Bench{}, 4)

	if len(variants) == 0 {
		t.Fatal("GenerateVariants returned no variants")
	}
	for _, champ := range variants[0].Champions {
		if champ == "Useless" {
			t.Error("GenerateVariants kept Useless on the board although it contributes nothing")
		}
	}
}

func TestGenerateVariantsKeepsContributingOwnedChampion(t *testing.T) {
	c := catalog.New()
	c.Traits["X"] = catalog.Trait{Key: "X", Breakpoints: []catalog.Breakpoint{{Style: "bronze", Min: 1}}}
	names := []string{"A", "B", "C", "D", "E", "F", "G", "H"}
	for _, n := range names {
		c.Champions[n] = catalog.Champion{Key: n, Traits: []string{"X"}}
	}

	brd := board.Board{Champions: []string{"H"}}
	variants := GenerateVariants(c, brd, board.Bench{}, 1)

	if len(variants) == 0 {
		t.Fatal("GenerateVariants returned no variants")
	}
	for _, champ := range variants[0].Champions {
		if champ == "H" {
			return
		}
	}
	t.Errorf("GenerateVariants dropped H, which is on the board and contributes to X: %v", variants[0].Champions)
}

func TestGenerateVariantsGivesNoPreferenceToBench(t *testing.T) {
	c := catalog.New()
	c.Traits["X"] = catalog.Trait{Key: "X", Breakpoints: []catalog.Breakpoint{{Style: "bronze", Min: 1}}}
	names := []string{"A", "B", "C", "D", "E", "F", "G", "H"}
	for _, n := range names {
		c.Champions[n] = catalog.Champion{Key: n, Traits: []string{"X"}}
	}

	bench := board.Bench{Champions: []string{"H"}}
	variants := GenerateVariants(c, board.Board{}, bench, 1)

	if len(variants) == 0 {
		t.Fatal("GenerateVariants returned no variants")
	}
	for _, champ := range variants[0].Champions {
		if champ == "H" {
			t.Errorf("H is on the bench and should get no preference: %v", variants[0].Champions)
		}
	}
}

func TestGenerateVariantsAreDistinct(t *testing.T) {
	c := catalog.New()
	c.Traits["X"] = catalog.Trait{Key: "X", Breakpoints: []catalog.Breakpoint{{Style: "bronze", Min: 2}}}
	names := []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J"}
	for _, n := range names {
		c.Champions[n] = catalog.Champion{Key: n, Traits: []string{"X"}}
	}

	variants := GenerateVariants(c, board.Board{}, board.Bench{}, 1)

	if len(variants) == 0 {
		t.Fatal("GenerateVariants returned no variants")
	}
	if len(variants) > 3 {
		t.Fatalf("GenerateVariants returned %d variants, the maximum is 3", len(variants))
	}

	seenFirstPick := make(map[string]bool)
	for i, v := range variants {
		if len(v.Champions) != TargetSize(1) {
			t.Errorf("variant %d has %d champions, want %d", i, len(v.Champions), TargetSize(1))
		}
		first := v.Champions[0]
		if seenFirstPick[first] {
			t.Errorf("variant %d repeats %q as its first champion", i, first)
		}
		seenFirstPick[first] = true
	}
}

func TestGenerateVariantsSuppressesDuplicateSubVariant(t *testing.T) {
	c := catalog.New()
	c.Traits["X"] = catalog.Trait{Key: "X", Breakpoints: []catalog.Breakpoint{{Style: "bronze", Min: 1}}}
	c.Champions["A"] = catalog.Champion{Key: "A", Traits: []string{"X"}}
	c.Champions["B"] = catalog.Champion{Key: "B", Traits: []string{"X"}}

	variants := GenerateVariants(c, board.Board{}, board.Bench{}, 1)

	if len(variants) == 0 {
		t.Fatal("GenerateVariants returned no variants")
	}
	if len(variants[0].Children) != 0 {
		t.Errorf("got %d sub-variants, want 0",
			len(variants[0].Children))
	}
}

func TestGrowFindsOptimumGreedyWouldMiss(t *testing.T) {
	c := catalog.New()
	c.Traits["Seed"] = catalog.Trait{Key: "Seed", Breakpoints: []catalog.Breakpoint{{Style: "bronze", Min: 1}}}
	c.Traits["Early"] = catalog.Trait{Key: "Early", Breakpoints: []catalog.Breakpoint{{Style: "bronze", Min: 2}}}
	c.Traits["Late1"] = catalog.Trait{Key: "Late1", Breakpoints: []catalog.Breakpoint{{Style: "bronze", Min: 2}}}

	c.Champions["Base1"] = catalog.Champion{Key: "Base1", Traits: []string{"Seed", "Early"}}
	c.Champions["Base2"] = catalog.Champion{Key: "Base2", Traits: []string{"Early"}}
	c.Champions["Decoy1"] = catalog.Champion{Key: "Decoy1", Traits: []string{"Early"}}
	c.Champions["Decoy2"] = catalog.Champion{Key: "Decoy2", Traits: []string{"Early"}}
	c.Champions["Decoy3"] = catalog.Champion{Key: "Decoy3", Traits: []string{"Early"}}
	c.Champions["Decoy4"] = catalog.Champion{Key: "Decoy4", Traits: []string{"Early"}}
	c.Champions["LateSeed"] = catalog.Champion{Key: "LateSeed", Traits: []string{"Late1"}}
	c.Champions["LatePartner"] = catalog.Champion{Key: "LatePartner", Traits: []string{"Late1"}}

	result := newSearch(c, Owned{}, 1).grow(nil, nil, nil)[0]

	if result.score.Strength != 3 {
		t.Errorf("grow found strength=%v (%v), want 3",
			result.score.Strength, result.champions)
	}
}

func TestGenerateVariantsFindsDeepTieSubVariant(t *testing.T) {
	c := catalog.New()
	c.Traits["Seed"] = catalog.Trait{Key: "Seed", Breakpoints: []catalog.Breakpoint{{Style: "bronze", Min: 1}}}
	c.Traits["Early"] = catalog.Trait{Key: "Early", Breakpoints: []catalog.Breakpoint{{Style: "bronze", Min: 4}}}
	c.Traits["Late1"] = catalog.Trait{Key: "Late1", Breakpoints: []catalog.Breakpoint{{Style: "bronze", Min: 2}}}
	c.Traits["Late2"] = catalog.Trait{Key: "Late2", Breakpoints: []catalog.Breakpoint{{Style: "bronze", Min: 2}}}

	c.Champions["Base1"] = catalog.Champion{Key: "Base1", Traits: []string{"Seed", "Early"}}
	c.Champions["Base2"] = catalog.Champion{Key: "Base2", Traits: []string{"Early"}}
	c.Champions["Base3"] = catalog.Champion{Key: "Base3", Traits: []string{"Early"}}
	c.Champions["Base4"] = catalog.Champion{Key: "Base4", Traits: []string{"Early"}}
	c.Champions["LateA1"] = catalog.Champion{Key: "LateA1", Traits: []string{"Late1"}}
	c.Champions["LateA2"] = catalog.Champion{Key: "LateA2", Traits: []string{"Late1"}}
	c.Champions["LateB1"] = catalog.Champion{Key: "LateB1", Traits: []string{"Late2"}}
	c.Champions["LateB2"] = catalog.Champion{Key: "LateB2", Traits: []string{"Late2"}}

	variants := GenerateVariants(c, board.Board{}, board.Bench{}, 1)

	if len(variants) == 0 {
		t.Fatal("GenerateVariants returned no variants")
	}
	if len(variants[0].Children) != 1 {
		t.Fatalf("got %d sub-variants, want 1", len(variants[0].Children))
	}
	if variants[0].Score.Strength != variants[0].Children[0].Score.Strength {
		t.Errorf("the sub-variant should tie on strength with the main one: %v vs %v",
			variants[0].Score.Strength, variants[0].Children[0].Score.Strength)
	}
	if signature(variants[0].Champions) == signature(variants[0].Children[0].Champions) {
		t.Error("the sub-variant should not be the same composition as the main one")
	}
}

func TestExtendIsDeterministicOnTies(t *testing.T) {
	c := catalog.New()
	c.Traits["NeedsFour"] = catalog.Trait{Key: "NeedsFour", Breakpoints: []catalog.Breakpoint{{Style: "bronze", Min: 4}}}
	c.Champions["Amy"] = catalog.Champion{Key: "Amy", Traits: []string{"NeedsFour"}}
	c.Champions["Zed"] = catalog.Champion{Key: "Zed", Traits: []string{"NeedsFour"}}

	first, _ := bestAddition(t, c, nil)

	for i := 0; i < 200; i++ {
		got, _ := bestAddition(t, c, nil)
		if got != first {
			t.Fatalf("run %d: best candidate was %q, the first run gave %q", i, got, first)
		}
	}
}

func TestSignatureIsOrderIndependent(t *testing.T) {
	a := signature([]string{"Illaoi", "Jinx", "Briar"})
	b := signature([]string{"Briar", "Illaoi", "Jinx"})
	if a != b {
		t.Errorf("signature() depends on order: %q vs %q", a, b)
	}
}

func TestGenerateVariantsNeverRepeatsAComposition(t *testing.T) {
	c := catalog.New()
	c.Traits["X"] = catalog.Trait{Key: "X", Breakpoints: []catalog.Breakpoint{{Style: "bronze", Min: 2}}}
	names := []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J"}
	for _, n := range names {
		c.Champions[n] = catalog.Champion{Key: n, Traits: []string{"X"}}
	}

	variants := GenerateVariants(c, board.Board{}, board.Bench{}, 1)

	seen := make(map[string]bool)
	for _, v := range variants {
		sig := signature(v.Champions)
		if seen[sig] {
			t.Errorf("composition repeated in the tree: %v", v.Champions)
		}
		seen[sig] = true
		for _, child := range v.Children {
			childSig := signature(child.Champions)
			if seen[childSig] {
				t.Errorf("sub-variant repeats a composition already shown: %v", child.Champions)
			}
			seen[childSig] = true
		}
	}
}
