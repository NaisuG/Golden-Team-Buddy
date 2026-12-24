// The only module that talks to Go. It turns what Wails returns into the types of
// domain/types.ts. Go sends an empty list as null, so lists are filled in here.

import * as App from '../../wailsjs/go/main/App';
import type { engine } from '../../wailsjs/go/models';
import type { BoardSummary, CatalogInfo, Champion, Variant } from '../domain/types';

export async function listChampions(): Promise<Champion[]> {
  return (await App.ListChampions()) ?? [];
}

export async function catalogInfo(): Promise<CatalogInfo> {
  return App.CatalogInfo();
}

export async function summarizeBoard(board: string[]): Promise<BoardSummary> {
  const summary = await App.SummarizeBoard(board);
  return {
    level: summary.Level,
    traits: (summary.Traits ?? []).map((t) => ({
      key: t.Key,
      name: t.Name,
      imageUrl: t.ImageURL,
      count: t.Count,
      style: t.Style,
      breakpoints: t.Breakpoints ?? [],
    })),
    shopOdds: (summary.ShopOdds ?? []).map((o) => ({
      cost: o.Cost,
      odds: o.Odds,
      suggested: o.Suggested,
    })),
  };
}

export async function generateVariants(board: string[], bench: string[]): Promise<Variant[]> {
  return ((await App.GenerateVariants(board, bench)) ?? []).map(toVariant);
}

function toVariant(v: engine.Variant): Variant {
  return {
    champions: v.Champions ?? [],
    added: v.Added ?? [],
    removed: v.Removed ?? [],
    traits: (v.Traits ?? []).map((t) => ({ name: t.Name, count: t.Count, style: t.Style })),
    pivot: v.Pivot,
    alternatives: (v.Children ?? []).map(toVariant),
  };
}
