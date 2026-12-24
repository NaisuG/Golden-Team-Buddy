import type { Champion, CostOdds } from '../domain/types';
import type { Zone } from '../state/planner';
import { el } from './dom';
import { makeDraggable } from './drag';
import { portrait } from './portrait';

/** Champions to choose from, grouped by cost like in the shop. */
export class Pool {
  private tiles = new Map<string, HTMLButtonElement>();
  private groups = new Map<number, { section: HTMLElement; odds: HTMLElement; champions: Champion[] }>();
  private noMatches = el('p', { class: 'hint', hidden: true }, 'No champion has that name.');

  constructor(root: HTMLElement, champions: Champion[], onAdd: (key: string, zone: Zone) => void) {
    const costs = [...new Set(champions.map((c) => c.cost))].sort((a, b) => a - b);
    for (const cost of costs) {
      const members = champions.filter((c) => c.cost === cost);
      const odds = el('span', { class: 'cost-odds' });
      const section = el(
        'section',
        { class: `cost-group cost-${cost}` },
        el('h3', {}, el('span', { class: 'cost-gem' }, String(cost)), odds),
        el('div', { class: 'cost-tiles' }, ...members.map((c) => this.tile(c, onAdd))),
      );
      this.groups.set(cost, { section, odds, champions: members });
    }
    root.replaceChildren(...[...this.groups.values()].map((g) => g.section), this.noMatches);
  }

  /** Shows only the champions whose name contains the text. */
  filter(text: string): void {
    const query = text.trim().toLowerCase();
    let any = false;
    for (const { section, champions } of this.groups.values()) {
      let visible = false;
      for (const champion of champions) {
        const matches = champion.name.toLowerCase().includes(query);
        this.tiles.get(champion.key)!.hidden = !matches;
        visible ||= matches;
      }
      section.hidden = !visible;
      any ||= visible;
    }
    this.noMatches.hidden = any;
  }

  /** Disables the champions that are already placed. */
  markPlaced(isPlaced: (key: string) => boolean): void {
    for (const [key, tile] of this.tiles) tile.disabled = isPlaced(key);
  }

  showOdds(odds: CostOdds[]): void {
    for (const [cost, group] of this.groups) {
      // 7-costs show up in the 5-cost slot of the shop.
      const match = odds.find((o) => o.cost === Math.min(cost, 5));
      group.odds.textContent = match ? `${Math.round(match.odds * 100)}%` : '';
      group.section.classList.toggle('unlikely', match !== undefined && !match.suggested);
      group.section.title = match && !match.suggested ? 'Not suggested at this level: under 5% in the shop' : '';
    }
  }

  private tile(champion: Champion, onAdd: (key: string, zone: Zone) => void): HTMLElement {
    const tile = el(
      'button',
      {
        class: `tile cost-${champion.cost}`,
        type: 'button',
        title: champion.name,
        'aria-label': `Add ${champion.name}, cost ${champion.cost}`,
      },
      portrait(champion),
      el('span', { class: 'tile-name' }, champion.name),
    );
    tile.addEventListener('click', (event) => onAdd(champion.key, event.shiftKey ? 'bench' : 'board'));
    tile.addEventListener('contextmenu', (event) => {
      event.preventDefault();
      if (!tile.disabled) onAdd(champion.key, 'bench');
    });
    makeDraggable(tile, champion.key);
    this.tiles.set(champion.key, tile);
    return tile;
  }
}
