// Partner Oathbreaker signature spells (#10199, ADR 0249 §8). A partner
// deck has two Oathbreakers and two signature spells, and each spell can
// be cast only while its own Oathbreaker is on the battlefield. The
// server names that Oathbreaker on the spell's command-zone card
// (CardView.signature_for, its instance ID); these helpers pair the two
// on the board and say which Oathbreaker a spell waits for. A deck with
// one Oathbreaker sends no pairing, and every helper leaves it as it was.

import type { CardView, GameView } from "./protocol";

/**
 * signatureOathbreakerName is the name of `spell`'s own Oathbreaker: the
 * server's `signature_for_name`, or else the card found among `pools`
 * (its owner's command zone, the battlefield). Undefined when the spell
 * names none or the Oathbreaker can't be seen.
 */
export function signatureOathbreakerName(
  spell: Pick<CardView, "signature_for" | "signature_for_name">,
  ...pools: readonly (readonly CardView[] | undefined)[]
): string | undefined {
  const id = spell.signature_for;
  if (!id) return undefined;
  if (spell.signature_for_name) return spell.signature_for_name;
  for (const pool of pools) {
    const found = pool?.find((c) => c.instance_id === id);
    if (found?.name) return found.name;
  }
  return undefined;
}

/**
 * pairCommandCards orders a command zone so each paired signature spell
 * sits right after its own Oathbreaker. A spell whose Oathbreaker has
 * left the zone keeps its place among the rest. Same array when nothing
 * is paired.
 */
export function pairCommandCards<T extends Pick<CardView, "instance_id" | "signature_for">>(
  cards: readonly T[],
): readonly T[] {
  const present = new Set(cards.map((c) => c.instance_id));
  const paired = cards.filter((c) => c.signature_for && present.has(c.signature_for));
  if (paired.length === 0) return cards;
  const out: T[] = [];
  for (const c of cards) {
    if (paired.includes(c)) continue;
    out.push(c);
    for (const s of paired) if (s.signature_for === c.instance_id) out.push(s);
  }
  return out;
}

/**
 * signatureWaitReason is why a partner deck's signature spell can't be
 * cast from the command zone right now, naming its Oathbreaker, when the
 * reason is that the Oathbreaker isn't on the battlefield under the
 * caster's control. Undefined otherwise, so the server's own reason (or
 * the timing and mana one) stands.
 */
export function signatureWaitReason(
  spell: CardView,
  view: Pick<GameView, "battlefield" | "seats">,
  viewerID: string | null,
): string | undefined {
  if (!spell.is_signature_spell || !spell.signature_for) return undefined;
  const onField = view.battlefield?.cards?.find((c) => c.instance_id === spell.signature_for);
  if (onField && onField.controller === viewerID) return undefined;
  const owner = view.seats.find((s) => s.id === spell.owner);
  const name = signatureOathbreakerName(spell, owner?.command?.cards, view.battlefield?.cards);
  if (!name) return undefined;
  return `You can cast ${spell.name} only while ${name} is on the battlefield under your control`;
}
