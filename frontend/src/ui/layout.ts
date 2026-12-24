import { BENCH_SLOTS } from '../state/planner';
import { el } from './dom';

const LEGAL_NOTICE =
  "Golden Team Buddy isn't endorsed by Riot Games and doesn't reflect the views or opinions of Riot Games or anyone " +
  'officially involved in producing or managing Riot Games properties. Riot Games, and all associated properties are ' +
  'trademarks or registered trademarks of Riot Games, Inc.';

/** Builds the fixed parts of the window and returns the ones that change. */
export function buildLayout(root: HTMLElement) {
  const traits = el('div', { class: 'panel-body' });
  const level = el('h2', {});
  const clear = el('button', { class: 'quiet', type: 'button' }, 'Clear board');
  const board = el('div', { class: 'board' });
  const benchCount = el('span', {});
  const bench = el('div', { class: 'bench' });
  const search = el('input', {
    class: 'search',
    type: 'search',
    placeholder: 'Search by name',
    'aria-label': 'Search champion by name',
    autocomplete: 'off',
  });
  const pool = el('div', { class: 'pool' });
  const generate = el('button', { class: 'primary', type: 'button' }, 'Generate variants');
  const variants = el('div', { class: 'panel-body', 'aria-live': 'polite' });
  const dataVersion = el('span', { class: 'data-version' });

  root.replaceChildren(
    el('aside', { class: 'panel traits' }, el('header', {}, el('h2', {}, 'Traits')), traits),
    el(
      'main',
      {},
      el('header', {}, level, clear),
      board,
      el('div', { class: 'bench-area' }, el('h3', {}, `Bench `, benchCount, ` of ${BENCH_SLOTS}`), bench),
      el(
        'div',
        { class: 'pool-bar' },
        search,
        el('p', { class: 'hint' }, 'Click adds to the board, right-click to the bench. You can also drag.'),
      ),
      pool,
    ),
    el('aside', { class: 'panel variants' }, el('header', {}, el('h2', {}, 'Variants'), generate), variants),
    el('footer', {}, dataVersion, el('span', {}, LEGAL_NOTICE)),
  );

  return { traits, level, clear, board, benchCount, bench, search, pool, generate, variants, dataVersion };
}
