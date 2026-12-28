// attackStage.ts — declaring attackers by toggling creatures (#3266).
//
// A click on a creature that can attack no longer declares it on the
// spot. It is STAGED: drawn as attacking, with nothing on the wire, and
// a second click takes it back out. The dock's primary then reads
// "Attack with N" and sends the whole staged set as ONE declare_attackers
// (one undo entry, one broadcast; the server takes a target per
// attacker, so a split attack is one declaration too). With nothing
// staged the primary reads No attacks, as before (#3267).
//
// Where a staged creature attacks (owner decision, the mockup's option
// 2): a creature with exactly one legal attack target is staged at it
// on the first click (every duel without a planeswalker or battle);
// otherwise the click selects it and a click on a player, planeswalker
// or battle stages it there, as the old two-click flow declared it.
// "Attack all" and the attackers picker still declare at once; they
// replace whatever was staged. A token pile's "Attack Bob with N" is
// staged like any other click (#4423), so it joins the set.
//
// All pure: Game.svelte owns the state.

import type { AttackerSelection } from "./exert";
import { exertUnanswered } from "./exert";
import { enlistUnanswered } from "./enlist";
import type { GameView } from "./protocol";

export interface StagedAttack {
  attacker: string;
  target: string;
  exert?: true;
  // #5658: the creature this attacker enlists (CR 702.154a).
  enlist?: string;
  // ADR 0224: the band this attacker is in (CR 702.22c).
  band?: number;
}

/** isStaged reports whether a creature is in the staged set. */
export function isStaged(stage: readonly StagedAttack[], cardID: string): boolean {
  return stage.some((s) => s.attacker === cardID);
}

/** unstage takes a creature out of the staged set. */
export function unstage(stage: readonly StagedAttack[], cardID: string): StagedAttack[] {
  return stage.filter((s) => s.attacker !== cardID);
}

/**
 * stageAt puts the selected creature in the staged set aimed at
 * `target`, replacing any earlier aim. Null while the exert or enlist
 * question is still open: nothing is staged until the player answers it.
 * A creature staged to attack is no longer enlisted by another staged
 * attacker (#5658: it can't do both, and the attack is the later choice).
 */
export function stageAt(
  stage: readonly StagedAttack[],
  sel: AttackerSelection,
  target: string,
): StagedAttack[] | null {
  if (exertUnanswered(sel) || enlistUnanswered(sel)) return null;
  const entry: StagedAttack =
    sel.exert === true
      ? { attacker: sel.cardID, target, exert: true }
      : { attacker: sel.cardID, target };
  if (sel.enlist) entry.enlist = sel.enlist;
  return [...withoutEnlisting(unstage(stage, sel.cardID), [sel.cardID]), entry];
}

/**
 * stageMany puts several creatures in the staged set at once, as a
 * token group's "Attack Bob with 3" does (#4423). Each replaces any
 * earlier aim of its own; every other staged creature stays exactly
 * as it was, which is the point: a group's attack must add to what
 * the player already staged, not send it alone and drop the rest.
 */
export function stageMany(
  stage: readonly StagedAttack[],
  entries: readonly StagedAttack[],
): StagedAttack[] {
  const ids = new Set(entries.map((e) => e.attacker));
  return [
    ...withoutEnlisting(
      stage.filter((s) => !ids.has(s.attacker)),
      [...ids],
    ),
    ...entries.map((e) => ({ ...e })),
  ];
}

/**
 * withoutEnlisting drops the enlist of every staged attacker that
 * enlists one of `ids` (#5658): those creatures are attacking now.
 */
function withoutEnlisting(stage: readonly StagedAttack[], ids: readonly string[]): StagedAttack[] {
  return stage.map((s) => {
    if (!s.enlist || !ids.includes(s.enlist)) return s;
    const { enlist: _dropped, ...rest } = s;
    return rest;
  });
}

/** unstageMany takes several creatures out of the staged set. */
export function unstageMany(
  stage: readonly StagedAttack[],
  ids: readonly string[],
): StagedAttack[] {
  const out = new Set(ids);
  return stage.filter((s) => !out.has(s.attacker));
}

/**
 * groupPickerSeed is what the attackers picker opens with checked when a
 * token group's "Attack Bob with N" opens it (an exert question or a
 * Phyrexian tax, #4423): the creatures already staged at Bob, then the
 * group's members. Nothing else the picker lists starts checked, so it
 * never adds a creature the player did not ask to send (#4430).
 */
export function groupPickerSeed(
  stage: readonly StagedAttack[],
  defender: string,
  groupIDs: readonly string[],
): string[] {
  const out = stage.filter((s) => s.target === defender).map((s) => s.attacker);
  for (const id of groupIDs) if (!out.includes(id)) out.push(id);
  return out;
}

/**
 * keptBesidePick is the part of the staged set that goes out beside the
 * picker's choice at `defender` when the picker was opened by a token
 * group (#4423). `shown` is every creature the picker lists and `chosen`
 * the ones checked in it. A staged creature aimed at the defender is the
 * picker's own row, so unchecking it takes it out; one aimed at another
 * seat stays as it is unless the player checked it here, which re-aims it.
 */
export function keptBesidePick(
  stage: readonly StagedAttack[],
  defender: string,
  shown: ReadonlySet<string>,
  chosen: readonly string[],
): StagedAttack[] {
  return stage
    .filter(
      (s) => !chosen.includes(s.attacker) && !(s.target === defender && shown.has(s.attacker)),
    )
    .map((s) => ({ ...s }));
}

/**
 * soleTarget is where a first click stages a creature without asking:
 * its one legal attack target, or null when it has several (or none)
 * and the player must point it at one.
 */
export function soleTarget(targets: readonly string[]): string | null {
  return targets.length === 1 ? targets[0]! : null;
}

/**
 * pruneStage drops staged creatures that can no longer attack (one that
 * died, was tapped or was declared some other way), and attacks aimed at
 * something that can't be attacked any more (#9499: a player who left, a
 * planeswalker or battle that is gone), keeping the rest in order. Returns
 * the same array when nothing changed.
 */
export function pruneStage(
  stage: StagedAttack[],
  canAttack: (cardID: string) => boolean,
  attackable: (target: string) => boolean = () => true,
): StagedAttack[] {
  const kept = stage.filter((s) => canAttack(s.attacker) && attackable(s.target));
  return kept.length === stage.length ? stage : kept;
}

/**
 * stillAttackable reads the server's own list of what the active player may
 * attack. A frame without the list says nothing, so every target stays.
 */
export function stillAttackable(view: GameView | null | undefined, target: string): boolean {
  const targets = view?.turn?.attack_targets;
  return !targets || targets.some((t) => t.id === target);
}

export interface StagedAttackParams {
  attackers: StagedAttack[];
  auto_tap: true;
  // #4198: Phyrexian symbols of the attack tax paid with 2 life each.
  phyrexian_life?: number;
}

/**
 * stagedParams is the one declare_attackers the primary sends, or null
 * with nothing staged. auto_tap pays a CR 508.1h attack tax from lands
 * (ADR 0080), as every other declaration does; it is inert without one.
 */
export function stagedParams(
  stage: readonly StagedAttack[],
  phyrexianLife = 0,
): StagedAttackParams | null {
  if (stage.length === 0) return null;
  const params: StagedAttackParams = { attackers: stage.map((s) => ({ ...s })), auto_tap: true };
  if (phyrexianLife > 0) params.phyrexian_life = phyrexianLife;
  return params;
}
