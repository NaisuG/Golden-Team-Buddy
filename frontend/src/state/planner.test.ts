import { describe, expect, it } from 'vitest';
import { BENCH_SLOTS, MAX_ON_BOARD, Planner } from './planner';

function withBoard(count: number): Planner {
  const planner = new Planner();
  for (let i = 0; i < count; i++) planner.add(`C${i}`, 'board');
  return planner;
}

describe('Planner', () => {
  it('adds a champion to the first free slot', () => {
    const planner = withBoard(2);
    planner.remove('C0');
    planner.add('New', 'board');
    expect(planner.slotsOf('board')[0]).toBe('New');
  });

  it('never has a champion on the board and the bench at once', () => {
    const planner = withBoard(1);
    expect(planner.add('C0', 'bench')).toBe(true);
    expect(planner.championsIn('board')).toEqual([]);
    expect(planner.championsIn('bench')).toEqual(['C0']);
  });

  it('does not repeat a champion in the same zone', () => {
    const planner = withBoard(1);
    expect(planner.add('C0', 'board')).toBe(false);
    expect(planner.championsIn('board')).toEqual(['C0']);
  });

  it('stops at the board limit even though there are free hexes', () => {
    const planner = withBoard(MAX_ON_BOARD);
    expect(planner.add('Extra', 'board')).toBe(false);
    expect(planner.place('Extra', 'board', 27)).toBe(false);
  });

  it('stops at the bench limit', () => {
    const planner = new Planner();
    for (let i = 0; i < BENCH_SLOTS; i++) planner.add(`B${i}`, 'bench');
    expect(planner.add('Extra', 'bench')).toBe(false);
  });

  it('can move a champion around a full board', () => {
    const planner = withBoard(MAX_ON_BOARD);
    expect(planner.place('C0', 'board', 27)).toBe(true);
    expect(planner.slotsOf('board')[0]).toBeNull();
    expect(planner.slotsOf('board')[27]).toBe('C0');
  });

  it('swaps two placed champions, even with a full board', () => {
    const planner = withBoard(MAX_ON_BOARD);
    planner.add('Benched', 'bench');
    expect(planner.place('Benched', 'board', 3)).toBe(true);
    expect(planner.slotsOf('board')[3]).toBe('Benched');
    expect(planner.championsIn('bench')).toEqual(['C3']);
  });

  it('replaces the champion of a slot with one that was not placed', () => {
    const planner = withBoard(2);
    planner.place('New', 'board', 1);
    expect(planner.championsIn('board')).toEqual(['C0', 'New']);
    expect(planner.isPlaced('C1')).toBe(false);
  });

  it('clears the board and the bench', () => {
    const planner = withBoard(3);
    planner.add('Benched', 'bench');
    planner.clear();
    expect(planner.championsIn('board')).toEqual([]);
    expect(planner.championsIn('bench')).toEqual([]);
  });
});
