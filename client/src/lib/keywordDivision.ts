// keywordDivision.ts — S82 GAP12, CR 601.2d: dividing a sacrificed
// creature's keyword abilities among an ability's targets (Some
// Disassembly Required). The server offers each sacrifice candidate's
// keyword abilities on the row (`divide_keywords`); the activator gives
// each to exactly one target, each target at least one, and the answer
// rides activate_ability as `keyword_division` (ability id → target id).

import type { KeywordAbilityView } from "./protocol";

/** A division: keyword ability id → target id. */
export type KeywordDivision = Record<string, string>;

/**
 * The starting division: round robin over the targets in pick order, so
 * every target has one as soon as there are enough abilities. The same
 * split the server's move enumerator suggests.
 */
export function roundRobinKeywords(
  abilities: KeywordAbilityView[],
  targets: string[],
): KeywordDivision {
  const out: KeywordDivision = {};
  if (targets.length === 0) return out;
  abilities.forEach((k, i) => {
    out[k.id] = targets[i % targets.length];
  });
  return out;
}

/**
 * What is wrong with a division, or null when the server will take it:
 * every ability to one of the targets and every target at least one.
 */
export function keywordDivisionProblem(
  abilities: KeywordAbilityView[],
  targets: string[],
  division: KeywordDivision,
): string | null {
  if (targets.length > abilities.length) {
    return `Only ${abilities.length} keyword ${abilities.length === 1 ? "ability" : "abilities"} for ${targets.length} targets`;
  }
  for (const k of abilities) {
    if (!targets.includes(division[k.id] ?? "")) return `Give ${k.label} to a target`;
  }
  for (const t of targets) {
    if (!abilities.some((k) => division[k.id] === t)) return "Give each target at least one";
  }
  return null;
}
