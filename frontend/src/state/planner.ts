// What the player has placed and the rules to move it. It knows nothing about the
// screen, so it can be tested on its own.

export const BOARD_ROWS = 4;
export const BOARD_COLUMNS = 7;
export const MAX_ON_BOARD = 10;
export const BENCH_SLOTS = 9;

export type Zone = 'board' | 'bench';

interface Place {
  zone: Zone;
  slot: number;
}

type Slots = (string | null)[];

export class Planner {
  private slots: Record<Zone, Slots> = {
    board: Array(BOARD_ROWS * BOARD_COLUMNS).fill(null),
    bench: Array(BENCH_SLOTS).fill(null),
  };

  /** Champions of a zone by slot, with null in the empty ones. */
  slotsOf(zone: Zone): readonly (string | null)[] {
    return this.slots[zone];
  }

  /** Champions of a zone, without the empty slots. */
  championsIn(zone: Zone): string[] {
    return this.slots[zone].filter((key) => key !== null);
  }

  isPlaced(key: string): boolean {
    return this.find(key) !== null;
  }

  isFull(zone: Zone): boolean {
    const max = zone === 'board' ? MAX_ON_BOARD : BENCH_SLOTS;
    return this.championsIn(zone).length >= max;
  }

  /** Puts a champion in the first free slot. Returns false if nothing changed. */
  add(key: string, zone: Zone): boolean {
    if (this.find(key)?.zone === zone) return false;
    const slot = this.slots[zone].indexOf(null);
    return slot !== -1 && this.place(key, zone, slot);
  }

  /**
   * Puts a champion in a slot. If the slot is taken, the two champions swap places,
   * or the new one takes over if it was not placed yet. Returns false if nothing
   * changed.
   */
  place(key: string, zone: Zone, slot: number): boolean {
    const from = this.find(key);
    if (from?.zone === zone && from.slot === slot) return false;

    const occupant = this.slots[zone][slot];
    const takesNewRoom = occupant === null && from?.zone !== zone;
    if (takesNewRoom && this.isFull(zone)) return false;

    if (from) this.slots[from.zone][from.slot] = occupant;
    this.slots[zone][slot] = key;
    return true;
  }

  remove(key: string): boolean {
    const from = this.find(key);
    if (!from) return false;
    this.slots[from.zone][from.slot] = null;
    return true;
  }

  clear(): void {
    this.slots.board.fill(null);
    this.slots.bench.fill(null);
  }

  private find(key: string): Place | null {
    for (const zone of ['board', 'bench'] as const) {
      const slot = this.slots[zone].indexOf(key);
      if (slot !== -1) return { zone, slot };
    }
    return null;
  }
}
