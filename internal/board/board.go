package board

import (
	"fmt"

	"github.com/NaisuG/Golden-Team-Buddy/internal/catalog"
)

const (
	MaxBoardSize = 10
	MaxBenchSize = 9
)

// Board holds the champions in play. Only these activate traits.
//
// Design decision: it is a plain list, with no hex positions. Traits depend on
// who is on the board, not on where they stand, so nothing would read a position.
type Board struct {
	Champions []string
}

func (b Board) Level() int {
	return len(b.Champions)
}

// Bench holds champions that are bought but not in play. It is a separate type
// from Board because benched champions do not activate traits.
type Bench struct {
	Champions []string
}

// Validate checks the board and bench limits, and rejects unknown or repeated champions.
func Validate(c *catalog.Catalog, brd Board, bch Bench) error {
	if len(brd.Champions) > MaxBoardSize {
		return fmt.Errorf("the board has %d champions, the maximum is %d", len(brd.Champions), MaxBoardSize)
	}
	if len(bch.Champions) > MaxBenchSize {
		return fmt.Errorf("the bench has %d champions, the maximum is %d", len(bch.Champions), MaxBenchSize)
	}

	seen := make(map[string]bool, len(brd.Champions)+len(bch.Champions))
	for _, key := range append(append([]string{}, brd.Champions...), bch.Champions...) {
		if _, ok := c.Champions[key]; !ok {
			return fmt.Errorf("unknown champion: %q", key)
		}
		if seen[key] {
			return fmt.Errorf("repeated champion: %q", key)
		}
		seen[key] = true
	}
	return nil
}
