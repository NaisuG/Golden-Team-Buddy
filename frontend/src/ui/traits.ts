import type { TraitProgress } from '../domain/types';
import { el } from './dom';

export function renderTraits(root: HTMLElement, traits: TraitProgress[]): void {
  if (traits.length === 0) {
    root.replaceChildren(el('p', { class: 'hint' }, 'Add champions to the board to see their traits.'));
    return;
  }
  root.replaceChildren(el('ul', { class: 'trait-list' }, ...traits.map(traitRow)));
}

function traitRow(trait: TraitProgress): HTMLElement {
  const steps = trait.breakpoints.map((min) =>
    el('span', { class: trait.count >= min ? 'step reached' : 'step' }, String(min)),
  );
  return el(
    'li',
    { class: `trait ${trait.style || 'inactive'}` },
    el('span', { class: 'trait-icon' }, icon(trait)),
    el('span', { class: 'trait-count' }, String(trait.count)),
    el('span', { class: 'trait-name' }, trait.name),
    el('span', { class: 'trait-steps', 'aria-label': `Breakpoints: ${trait.breakpoints.join(', ')}` }, ...steps),
  );
}

function icon(trait: TraitProgress): HTMLElement | null {
  if (!trait.imageUrl) return null;
  const image = el('img', { src: trait.imageUrl, alt: '' });
  image.addEventListener('error', () => image.remove());
  return image;
}
