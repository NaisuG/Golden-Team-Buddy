// checkdata prueba el motor por consola con el catálogo embebido.
//
// Uso: go run ./cmd/checkdata [key del tablero ...]
// Sin argumentos usa el primer campeón de costo 1, ordenado por key.
package main

import (
	"fmt"
	"log"
	"os"
	"sort"
	"strings"

	"github.com/NaisuG/Golden-Team-Buddy/internal/board"
	"github.com/NaisuG/Golden-Team-Buddy/internal/catalog"
	"github.com/NaisuG/Golden-Team-Buddy/internal/engine"
)

func main() {
	c, err := catalog.LoadEmbedded()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Set %d, parche %s: %d campeones, %d traits\n", c.Set, c.Patch, len(c.Champions), len(c.Traits))
	for _, e := range c.Validate() {
		fmt.Println("problema en el catálogo:", e)
	}

	keys := os.Args[1:]
	if len(keys) == 0 {
		keys = []string{firstCheapest(c)}
	}
	brd := board.Board{Champions: keys}
	if err := board.Validate(c, brd, board.Bench{}); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Tablero:", names(c, keys))

	variants := engine.GenerateVariants(c, brd, board.Bench{}, brd.Level())
	for i, v := range variants {
		fmt.Printf("\n%d) %s\n   %s\n", i+1, names(c, v.Champions), formatTraits(v.Traits))
		for j, sub := range v.Children {
			fmt.Printf("   %d%c) %s\n       %s\n", i+1, rune('a'+j), names(c, sub.Champions), formatTraits(sub.Traits))
		}
	}
}

func firstCheapest(c *catalog.Catalog) string {
	keys := make([]string, 0, len(c.Champions))
	for key, champ := range c.Champions {
		if champ.Cost == 1 {
			keys = append(keys, key)
		}
	}
	if len(keys) == 0 {
		log.Fatal("el catálogo no tiene campeones de costo 1")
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
