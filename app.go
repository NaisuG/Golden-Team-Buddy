package main

import (
	"context"
	"log"
	"sort"

	"github.com/NaisuG/Golden-Team-Buddy/internal/board"
	"github.com/NaisuG/Golden-Team-Buddy/internal/catalog"
	"github.com/NaisuG/Golden-Team-Buddy/internal/engine"
)

type App struct {
	ctx     context.Context
	catalog *catalog.Catalog
}

func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	c, err := catalog.LoadEmbedded()
	if err != nil {
		log.Fatalf("could not load the catalog: %v", err)
	}
	a.catalog = c
}

// GenerateVariants returns the suggested compositions for the given board and bench.
func (a *App) GenerateVariants(boardChampions []string, benchChampions []string) ([]engine.Variant, error) {
	brd := board.Board{Champions: boardChampions}
	bch := board.Bench{Champions: benchChampions}
	if err := board.Validate(a.catalog, brd, bch); err != nil {
		return nil, err
	}
	return engine.GenerateVariants(a.catalog, brd, bch, brd.Level()), nil
}

// SummarizeBoard returns the level, traits and shop odds of a board.
func (a *App) SummarizeBoard(boardChampions []string) (engine.Summary, error) {
	if err := board.Validate(a.catalog, board.Board{Champions: boardChampions}, board.Bench{}); err != nil {
		return engine.Summary{}, err
	}
	return engine.Summarize(a.catalog, boardChampions), nil
}

// CatalogInfo tells which set and patch the embedded data belongs to.
type CatalogInfo struct {
	Set   int    `json:"set"`
	Patch string `json:"patch"`
}

// CatalogInfo returns the set and patch the app was built with.
func (a *App) CatalogInfo() CatalogInfo {
	return CatalogInfo{Set: a.catalog.Set, Patch: a.catalog.Patch}
}

// ListChampions returns every champion in the set, sorted by name.
func (a *App) ListChampions() []catalog.Champion {
	champions := make([]catalog.Champion, 0, len(a.catalog.Champions))
	for _, champ := range a.catalog.Champions {
		champions = append(champions, champ)
	}
	sort.Slice(champions, func(i, j int) bool {
		return champions[i].Name < champions[j].Name
	})
	return champions
}
