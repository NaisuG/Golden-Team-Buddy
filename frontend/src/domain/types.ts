// The shapes the interface works with. They are written by hand, separate from
// the classes Wails generates in wailsjs/, so that a change in Go is handled in one
// place (api/backend.ts) and not all over the interface.

export interface Champion {
  key: string;
  name: string;
  cost: number;
  imageUrl?: string;
}

export interface ActiveTrait {
  name: string;
  count: number;
  style: string;
}

export interface TraitProgress {
  key: string;
  name: string;
  imageUrl?: string;
  count: number;
  /** Style of the breakpoint reached, empty if the trait is not active. */
  style: string;
  breakpoints: number[];
}

export interface CostOdds {
  cost: number;
  odds: number;
  /** Whether GTB suggests champions of this cost at the current level. */
  suggested: boolean;
}

export interface BoardSummary {
  level: number;
  traits: TraitProgress[];
  shopOdds: CostOdds[];
}

export interface Variant {
  champions: string[];
  added: string[];
  removed: string[];
  traits: ActiveTrait[];
  pivot: boolean;
  alternatives: Variant[];
}

export interface CatalogInfo {
  set: number;
  patch: string;
}
