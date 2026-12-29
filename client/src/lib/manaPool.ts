import type { ManaPoolRun } from "./protocol";

// manaPool.ts: reading PlayerView.mana_pool, which is runs of one
// colour (#3041), not one letter per mana.

// manaPoolRuns is the pool as runs, also reading the pre-#3041 form
// (one bare letter per mana) as runs of one, so a frame recorded
// before runs (a replay, a stored view) still draws.
export function manaPoolRuns(pool: readonly (ManaPoolRun | string)[] | undefined): ManaPoolRun[] {
  const out: ManaPoolRun[] = [];
  for (const run of pool ?? []) {
    out.push(typeof run === "string" ? { color: run, count: 1 } : run);
  }
  return out;
}

// manaPoolTotal is how many mana a seat has floating.
export function manaPoolTotal(pool: readonly ManaPoolRun[] | undefined): number {
  let n = 0;
  for (const run of manaPoolRuns(pool)) n += run.count;
  return n;
}

// manaPoolOf builds a pool from one letter per mana, in order, folding
// adjacent letters of one colour into a run, as the server does. For
// tests and fixtures that think in mana.
export function manaPoolOf(...colors: string[]): ManaPoolRun[] {
  const out: ManaPoolRun[] = [];
  for (const color of colors) {
    const last = out[out.length - 1];
    if (last && last.color === color) last.count++;
    else out.push({ color, count: 1 });
  }
  return out;
}

// #9866: what the pool pips tell apart. Mana a spend restriction
// narrows (Powerstone's, Food Chain's) can't pay for everything the
// same colour can, and kept mana (Birgi's, a colour Upwelling keeps)
// is still there after the step ends. Everything else is ordinary.
export interface ManaPoolGroup {
  color: string;
  count: number;
  restricted: boolean;
  keeps: boolean;
}

const GROUP_COLORS = ["W", "U", "B", "R", "G", "C"];

// manaPoolGroups sums the pool's runs by colour (W U B R G C, then any
// other letter in pool order), and within a colour by whether the mana
// is restricted and whether it is kept: ordinary mana first, then
// restricted, then kept. Empty groups are left out.
export function manaPoolGroups(
  pool: readonly (ManaPoolRun | string)[] | undefined,
): ManaPoolGroup[] {
  const byKey = new Map<string, ManaPoolGroup>();
  for (const run of manaPoolRuns(pool)) {
    if (run.count <= 0) continue;
    const color = run.color.toUpperCase();
    const restricted = (run.restrictions?.length ?? 0) > 0;
    const keeps = !!run.keeps;
    const key = `${color}|${restricted}|${keeps}`;
    const g = byKey.get(key);
    if (g) g.count += run.count;
    else byKey.set(key, { color, count: run.count, restricted, keeps });
  }
  const colorRank = (c: string) => {
    const i = GROUP_COLORS.indexOf(c);
    return i < 0 ? GROUP_COLORS.length : i;
  };
  const kindRank = (g: ManaPoolGroup) => (g.keeps ? 2 : 0) + (g.restricted ? 1 : 0);
  // Array.prototype.sort is stable, so letters outside WUBRGC keep their
  // pool order.
  return [...byKey.values()].sort(
    (a, b) => colorRank(a.color) - colorRank(b.color) || kindRank(a) - kindRank(b),
  );
}

// manaLostAtStepEnd is how many of the pool's mana the end of the
// current step takes away: every run the server didn't mark `keeps`.
export function manaLostAtStepEnd(pool: readonly (ManaPoolRun | string)[] | undefined): number {
  let n = 0;
  for (const run of manaPoolRuns(pool)) if (!run.keeps) n += run.count;
  return n;
}
