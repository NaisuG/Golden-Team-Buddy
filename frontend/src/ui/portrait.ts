import type { Champion } from '../domain/types';
import { el } from './dom';

/**
 * A champion's picture. The name is always behind it, so it shows by itself when
 * the image cannot be loaded, for example without a connection.
 */
export function portrait(champion: Champion): HTMLElement {
  const box = el('span', { class: 'portrait' }, el('span', { class: 'portrait-name' }, champion.name));
  if (champion.imageUrl) {
    const image = el('img', { src: champion.imageUrl, alt: '', draggable: 'false' });
    image.addEventListener('load', () => box.classList.add('loaded'));
    image.addEventListener('error', () => image.remove());
    box.append(image);
  }
  return box;
}
