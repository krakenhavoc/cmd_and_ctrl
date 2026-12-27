import type { ActivatedAbilityView } from "./protocol";

// abilityX.ts — the arithmetic behind the X picker an activated
// ability opens (CR 602.2b), kept out of Board.svelte so it can be
// tested without a component harness.
//
// An ability's X is the SAME question a spell's X is, asked at the
// same point in the announcement, so it reuses XCostModal. What is
// different is the price and the floor, and both come off the wire
// rather than being re-derived from a cost string on this side:
//
//   x_slots  how many {X} tokens the cost carries. Treasure Vault's
//            "{X}{X}" is two, so the same mana buys half the X.
//   min_x    the printed floor. Helm of Obedience's "X can't be 0"
//            ships 1, and the server refuses anything under it.
//
// Re-parsing "{X}{X}" here would make the client a second parser of
// a syntax the server already owns, which is how the two drift.

// abilityDemandsX reports whether activating this ability needs the
// X prompt. The server derives the flag from the cost string, so
// there is exactly one place that reads the braces.
export function abilityDemandsX(ability: ActivatedAbilityView): boolean {
  return ability.demands_x === true;
}

// abilityMinX is the smallest value the player may announce. Absent
// means the ordinary floor of zero; a negative on the wire is
// nonsense and clamps to zero rather than being trusted.
export function abilityMinX(ability: ActivatedAbilityView): number {
  return Math.max(0, ability.min_x ?? 0);
}

// abilityXSlots is how many {X} tokens the cost carries. Anything
// missing or nonsensical reads as one, which is what every printed
// {X} but Treasure Vault's is — the safe direction, because it
// over-estimates the price rather than under-estimating it.
export function abilityXSlots(ability: ActivatedAbilityView): number {
  const n = ability.x_slots ?? 1;
  return n >= 1 ? n : 1;
}

// suggestedAbilityX is the picker's opening guess: the caller's
// estimate of spendable mana, divided by the number of {X} slots,
// and never below the printed floor.
//
// It is a suggestion, not a limit. The modal's live auto-tap preview
// is the real check, and the server's cost gate is the real answer —
// the guess exists so the common case is one keystroke of confirming
// rather than several of typing.
//
// ADR 0129 §8: for "Pay X {E}" the guess is also held under the energy
// the seat can pay, and with no {X} in the mana (Sphinx of the
// Revelation's "{W}{U}{U}, {T}, Pay X {E}") the energy alone is the
// guess.
//
// #1944: for a −X loyalty cost the guess is the largest X that leaves
// the planeswalker standing, one under its loyalty. The player can
// still type the whole loyalty.
export function suggestedAbilityX(
  ability: ActivatedAbilityView,
  availableMana: number,
  energy = 0,
  loyalty = 0,
): number {
  const floor = abilityMinX(ability);
  // #8887: X paid in life starts from nothing; the player says how much.
  if (ability.life_cost_x) return floor;
  // S9-12: a "Blight X" cost pays no mana for X; its ceiling is the guess.
  const blightMax = abilityBlightMaxX(ability);
  if (blightMax !== undefined) return Math.max(floor, blightMax);
  const loyaltyMax = abilityLoyaltyMaxX(ability, loyalty);
  if (loyaltyMax !== undefined) return Math.max(floor, loyaltyMax - 1);
  const energyMax = abilityEnergyMaxX(ability, energy);
  if (energyMax !== undefined && ability.x_slots === undefined) {
    return Math.max(floor, energyMax);
  }
  let affordable = Math.floor(Math.max(0, availableMana) / abilityXSlots(ability));
  if (energyMax !== undefined) affordable = Math.min(affordable, energyMax);
  return Math.max(floor, affordable);
}

// abilityLoyaltyMaxX is the largest X a −X loyalty cost lets the
// player announce: the loyalty on the permanent (CR 606.6, #1944).
// Undefined for an ability with no loyalty X.
export function abilityLoyaltyMaxX(
  ability: ActivatedAbilityView,
  loyalty: number,
): number | undefined {
  if (!ability.loyalty_cost_x) return undefined;
  return Math.max(0, loyalty + (ability.loyalty_cost ?? 0));
}

// abilityMaxX is the ceiling the X picker holds an ability's X under:
// the life for "Pay X life", the energy for "Pay X {E}", the loyalty for a −X loyalty cost, and
// undefined (no ceiling) otherwise.
export function abilityMaxX(
  ability: ActivatedAbilityView,
  energy: number,
  loyalty: number,
): number | undefined {
  return (
    abilityLifeMaxX(ability) ??
    abilityBlightMaxX(ability) ??
    abilityLoyaltyMaxX(ability, loyalty) ??
    abilityEnergyMaxX(ability, energy)
  );
}

// abilityLifeMaxX is the largest X a "Pay X life" cost lets the player
// announce (Krumar Initiate, #8887), which the server ships as
// `life_x_max`. Undefined for an ability with no life X.
export function abilityLifeMaxX(ability: ActivatedAbilityView): number | undefined {
  if (!ability.life_cost_x) return undefined;
  return Math.max(0, ability.life_x_max ?? 0);
}

// abilityBlightMaxX is the largest X a "Blight X" cost lets the player
// announce: the greatest toughness among their creatures, which the
// server ships as `blight_x_max` (S9-12, Blighted Nightmare). Undefined
// for an ability with no blight X.
export function abilityBlightMaxX(ability: ActivatedAbilityView): number | undefined {
  if (!ability.blight_x) return undefined;
  return Math.max(0, ability.blight_x_max ?? 0);
}

// abilityEnergyMaxX is the largest X a "Pay X {E}" ability lets the
// seat announce: its energy less any printed energy beside the X
// (CR 118.3). Undefined for an ability with no energy X.
export function abilityEnergyMaxX(
  ability: ActivatedAbilityView,
  energy: number,
): number | undefined {
  if (!ability.energy_cost_x) return undefined;
  return Math.max(0, energy - (ability.energy_cost ?? 0));
}
