import type { Champion, Variant } from '../domain/types';
import { el } from './dom';
import { portrait } from './portrait';

type FindChampion = (key: string) => Champion;

export function renderVariants(root: HTMLElement, variants: Variant[], find: FindChampion): void {
  if (variants.length === 0) {
    showMessage(root, 'There are no variants for this board.');
    return;
  }
  root.replaceChildren(
    ...variants.map((variant, i) =>
      el(
        'article',
        { class: variant.pivot ? 'variant pivot' : 'variant' },
        ...team(variant, `${i + 1}`, title(variant), find),
        ...variant.alternatives.map((alternative, j) =>
          el(
            'div',
            { class: 'alternative' },
            ...team(alternative, `${i + 1}${String.fromCharCode(97 + j)}`, 'Equally good alternative', find),
          ),
        ),
      ),
    ),
  );
}

export function showMessage(root: HTMLElement, text: string, isError = false): void {
  root.replaceChildren(el('p', { class: isError ? 'hint error' : 'hint', role: isError ? 'alert' : undefined }, text));
}

function title(variant: Variant): string {
  if (variant.pivot) return 'Pivot around your bench';
  const out = variant.removed.length;
  if (out === 0) return 'Keeps your whole board';
  return out === 1 ? 'Replaces 1 champion' : `Replaces ${out} champions`;
}

function team(variant: Variant, label: string, heading: string, find: FindChampion): HTMLElement[] {
  const added = new Set(variant.added);
  const tiles = variant.champions.map((key) => {
    const champion = find(key);
    const isNew = added.has(key);
    return el(
      'li',
      { class: `mini cost-${champion.cost}${isNew ? ' new' : ''}`, title: isNew ? `${champion.name} (new)` : champion.name },
      portrait(champion),
    );
  });
  return [
    el('h3', {}, el('span', { class: 'variant-label' }, label), heading),
    el('ul', { class: 'team' }, ...tiles),
    changes(variant, find),
    el(
      'ul',
      { class: 'chips' },
      ...variant.traits.map((t) => el('li', { class: `chip ${t.style}` }, `${t.count} ${t.name}`)),
    ),
  ];
}

function changes(variant: Variant, find: FindChampion): HTMLElement {
  const names = (keys: string[]) => keys.map((key) => find(key).name).join(', ');
  const line = (label: string, keys: string[]) =>
    keys.length > 0 && el('div', { class: label.toLowerCase() }, el('dt', {}, label), el('dd', {}, names(keys)));
  return el('dl', { class: 'changes' }, line('In', variant.added), line('Out', variant.removed));
}
