import type { Champion } from '../domain/types';
import { BOARD_COLUMNS, BOARD_ROWS, type Planner, type Zone } from '../state/planner';
import { el } from './dom';
import { makeDraggable, makeDropTarget } from './drag';
import { portrait } from './portrait';

export interface SlotActions {
  drop(key: string, zone: Zone, slot: number): void;
  remove(key: string): void;
}

type FindChampion = (key: string) => Champion;

export function renderBoard(root: HTMLElement, planner: Planner, find: FindChampion, actions: SlotActions): void {
  const slots = planner.slotsOf('board');
  const rows = Array.from({ length: BOARD_ROWS }, (_, row) => {
    const start = row * BOARD_COLUMNS;
    const cells = slots
      .slice(start, start + BOARD_COLUMNS)
      .map((key, column) => slot('hex', key, 'board', start + column, find, actions));
    return el('div', { class: 'hex-row' }, ...cells);
  });
  root.replaceChildren(...rows);
}

export function renderBench(root: HTMLElement, planner: Planner, find: FindChampion, actions: SlotActions): void {
  root.replaceChildren(
    ...planner.slotsOf('bench').map((key, index) => slot('seat', key, 'bench', index, find, actions)),
  );
}

function slot(
  shape: 'hex' | 'seat',
  key: string | null,
  zone: Zone,
  index: number,
  find: FindChampion,
  actions: SlotActions,
): HTMLElement {
  let cell: HTMLElement;
  if (key === null) {
    cell = el('div', { class: `${shape} empty` });
  } else {
    const champion = find(key);
    cell = el(
      'button',
      {
        class: `${shape} filled cost-${champion.cost}`,
        type: 'button',
        title: `${champion.name}, cost ${champion.cost}. Click to remove`,
        'aria-label': `Remove ${champion.name} from the ${zone}`,
      },
      portrait(champion),
      el('span', { class: 'slot-name' }, champion.name),
    );
    cell.addEventListener('click', () => actions.remove(key));
    makeDraggable(cell, key);
  }
  makeDropTarget(cell, (dropped) => actions.drop(dropped, zone, index));
  return cell;
}
