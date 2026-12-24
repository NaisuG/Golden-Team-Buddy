package board

import (
	"testing"

	"github.com/NaisuG/Golden-Team-Buddy/internal/catalog"
)

func testCatalog(keys ...string) *catalog.Catalog {
	c := catalog.New()
	for _, key := range keys {
		c.Champions[key] = catalog.Champion{Key: key}
	}
	return c
}

func TestValidateAcceptsValidBoard(t *testing.T) {
	c := testCatalog("A", "B", "C")
	if err := Validate(c, Board{Champions: []string{"A", "B"}}, Bench{Champions: []string{"C"}}); err != nil {
		t.Errorf("Validate() = %v, want nil", err)
	}
}

func TestValidateRejectsInvalidInput(t *testing.T) {
	c := testCatalog("A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K")

	cases := []struct {
		name string
		brd  Board
		bch  Bench
	}{
		{name: "board over the limit", brd: Board{Champions: []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K"}}},
		{name: "bench over the limit", bch: Bench{Champions: []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J"}}},
		{name: "unknown champion", brd: Board{Champions: []string{"Z"}}},
		{name: "repeated on board", brd: Board{Champions: []string{"A", "A"}}},
		{name: "repeated across board and bench", brd: Board{Champions: []string{"A"}}, bch: Bench{Champions: []string{"A"}}},
	}

	for _, tc := range cases {
		if err := Validate(c, tc.brd, tc.bch); err == nil {
			t.Errorf("%s: Validate() = nil, want an error", tc.name)
		}
	}
}
