// checkdata runs the engine from the console against the embedded catalog.
//
// Usage: go run ./cmd/checkdata [-bench key,key] [board champion key ...]
// With no arguments it uses the first 1-cost champion, sorted by key.
package main

import (
	"flag"
	"fmt"
	"log"
	"sort"
	"strings"

	"github.com/NaisuG/Golden-Team-Buddy/internal/board"
	"github.com/NaisuG/Golden-Team-Buddy/internal/catalog"
	"github.com/NaisuG/Golden-Team-Buddy/internal/engine"
)

func main() {
	benchFlag := flag.String("bench", "", "bench champion keys, separated by commas")
	flag.Parse()

	c, err := catalog.LoadEmbedded()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Set %d, patch %s: %d champions, %d traits\n", c.Set, c.Patch, len(c.Champions), len(c.Traits))
	for _, e := range c.Validate() {
		fmt.Println("catalog problem:", e)
	}

	keys := flag.Args()
	if len(keys) == 0 {
		keys = []string{firstCheapest(c)}
	}
	brd := board.Board{Champions: keys}
	var bch board.Bench
	if *benchFlag != "" {
		bch.Champions = strings.Split(*benchFlag, ",")
	}
	if err := board.Validate(c, brd, bch); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Board:", names(c, keys))
	fmt.Println("Bench:", names(c, bch.Champions))

	for i, v := range engine.GenerateVariants(c, brd, bch, brd.Level()) {
		label := fmt.Sprint(i + 1)
		if v.Pivot {
			label += " (pivot)"
		}
		printVariant(c, label, v)
		for j, sub := range v.Children {
			printVariant(c, fmt.Sprintf("%d%c", i+1, rune('a'+j)), sub)
		}
	}
}

func printVariant(c *catalog.Catalog, label string, v engine.Variant) {
	fmt.Printf("\n%s) %s\n", label, names(c, v.Champions))
	fmt.Printf("   out: %s | in: %s\n", names(c, v.Removed), names(c, v.Added))
	fmt.Printf("   %s | strength %.2f\n", formatTraits(v.Traits), v.Score.Strength)
}

func firstCheapest(c *catalog.Catalog) string {
	keys := make([]string, 0, len(c.Champions))
	for key, champ := range c.Champions {
		if champ.Cost == 1 {
			keys = append(keys, key)
		}
	}
	if len(keys) == 0 {
		log.Fatal("the catalog has no 1-cost champions")
	}
	sort.Strings(keys)
	return keys[0]
}

func names(c *catalog.Catalog, keys []string) string {
	out := make([]string, len(keys))
	for i, key := range keys {
		out[i] = c.Champions[key].Name
	}
	return strings.Join(out, ", ")
}

func formatTraits(traits []engine.ActiveTrait) string {
	parts := make([]string, len(traits))
	for i, t := range traits {
		parts[i] = fmt.Sprintf("%d %s (%s)", t.Count, t.Name, t.Style)
	}
	return strings.Join(parts, ", ")
}
