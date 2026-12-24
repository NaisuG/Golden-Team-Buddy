import '@fontsource/barlow-semi-condensed/latin-400.css';
import '@fontsource/barlow-semi-condensed/latin-600.css';
import './styles/base.css';
import './styles/board.css';
import './styles/pool.css';
import './styles/panels.css';

import { catalogInfo, generateVariants, listChampions, summarizeBoard } from './api/backend';
import type { Champion } from './domain/types';
import { MAX_ON_BOARD, Planner, type Zone } from './state/planner';
import { buildLayout } from './ui/layout';
import { Pool } from './ui/pool';
import { renderBench, renderBoard } from './ui/slots';
import { renderTraits } from './ui/traits';
import { renderVariants, showMessage } from './ui/variants';

const START_HINT = 'Place at least one champion on the board, then generate variants.';

const view = buildLayout(document.querySelector<HTMLElement>('#app')!);
const planner = new Planner();
const champions = new Map<string, Champion>();
let pool: Pool | undefined;

/** Goes up with every change, to discard answers from Go that arrive late. */
let revision = 0;

function find(key: string): Champion {
  return champions.get(key) ?? { key, name: key, cost: 1 };
}

const slotActions = {
  drop: (key: string, zone: Zone, slot: number) => update(planner.place(key, zone, slot)),
  remove: (key: string) => update(planner.remove(key)),
};

function update(changed: boolean): void {
  if (!changed) return;
  revision++;
  render();
  view.variants.classList.add('outdated');
  void refreshSummary();
}

function render(): void {
  const board = planner.championsIn('board');
  renderBoard(view.board, planner, find, slotActions);
  renderBench(view.bench, planner, find, slotActions);
  pool?.markPlaced((key) => planner.isPlaced(key));

  view.level.textContent = levelText(board.length);
  view.level.title = `The level is the number of champions on the board, up to ${MAX_ON_BOARD}`;
  view.benchCount.textContent = String(planner.championsIn('bench').length);
  view.generate.disabled = board.length === 0;
  view.clear.disabled = board.length === 0 && planner.championsIn('bench').length === 0;
}

function levelText(level: number): string {
  if (level === 0) return 'Empty board';
  return level === MAX_ON_BOARD ? `Level ${level}, board full` : `Level ${level}`;
}

async function refreshSummary(): Promise<void> {
  const asked = revision;
  try {
    const summary = await summarizeBoard(planner.championsIn('board'));
    if (asked !== revision) return;
    renderTraits(view.traits, summary.traits);
    pool?.showOdds(summary.shopOdds);
  } catch (error) {
    console.error(error);
  }
}

async function generate(): Promise<void> {
  const asked = revision;
  view.generate.disabled = true;
  view.generate.textContent = 'Generating...';
  try {
    const variants = await generateVariants(planner.championsIn('board'), planner.championsIn('bench'));
    renderVariants(view.variants, variants, find);
    view.variants.scrollTop = 0;
    view.variants.classList.toggle('outdated', asked !== revision);
  } catch (error) {
    showMessage(view.variants, `Could not generate variants: ${error}`, true);
  } finally {
    view.generate.textContent = 'Generate variants';
    view.generate.disabled = planner.championsIn('board').length === 0;
  }
}

function clear(): void {
  planner.clear();
  update(true);
  view.variants.classList.remove('outdated');
  showMessage(view.variants, START_HINT);
}

async function start(): Promise<void> {
  view.generate.addEventListener('click', () => void generate());
  view.clear.addEventListener('click', clear);
  view.search.addEventListener('input', () => pool?.filter(view.search.value));
  showMessage(view.variants, START_HINT);
  renderTraits(view.traits, []);
  render();

  try {
    const [list, info] = await Promise.all([listChampions(), catalogInfo()]);
    for (const champion of list) champions.set(champion.key, champion);
    pool = new Pool(view.pool, list, (key, zone) => update(planner.add(key, zone)));
    view.dataVersion.textContent = `Set ${info.set}, patch ${info.patch}`;
  } catch (error) {
    showMessage(view.pool, `Could not load the champions: ${error}`, true);
  }
}

void start();
