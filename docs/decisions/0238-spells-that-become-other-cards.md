# ADR 0238 — Spells that become other cards

**Status:** Proposed · 2026-12-09 · S82 — Card coverage: sets outside Standard, newest first ([#6479](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6479), seam S11-02 of `s82/GAP11PLAN.md` on `work/s82-cards`).
**Numbering:** checked on 2026-12-09 after `git fetch` of every head, with the loop in [README.md](README.md#picking-a-number) over `docs/decisions/` on all 2,070 remote branches. `develop` ends at 0237 and `feat/s82-seam11-05-pause-windows` holds 0239, so this is **0238**, the number the plan reserved for S11-02.
**Builds on:** the cast-as object of seam S8-25 (`game/cast_as.go`) and S10-16 (`game/cast_as_until_eot.go`), CR 707 copy effects (`game/copy.go`, `game/duration_copy.go`), CR 115.7 retargeting (`game/retarget.go`), the either/or additional cost of [ADR 0100](0100-delve-either-or-and-variable-sacrifice-costs.md) §2, ADR 0041 P3 (the closure ratchet) and #522 (snapshots additive within a version).

---

## Context

Three cards make a spell, or a card being cast, into another card:

- **Transcantation:** "Target instant or sorcery spell becomes a copy of Lightning Bolt. Its controller may choose new targets for it." A spell already on the stack takes another card's characteristics, target clause and resolution.
- **Kallist Rhoka:** "When you cast Kallist Rhoka, you may choose a creature or planeswalker on the battlefield. Kallist Rhoka becomes a copy of that creature or planeswalker, and that creature or planeswalker becomes a copy of Kallist Rhoka." A copy effect on a spell that carries to the permanent it becomes (CR 400.7a), and a two-way exchange of copiable values.
- **Banned Eldraine Card:** "As an additional cost to play Banned Eldraine Card, pay {B}, {3}{R}{G}, {3}{R}, {2}, {0}, or {1}{G}. It becomes a copy respectively of Cauldron Familiar, Escape to the Wilds, Fires of Invention, Lucky Clover, Mystic Sanctuary, Once Upon A Time for the rest of the game in all zones." A pay-one-of-N cost that picks the card, and a copy that no zone change ends.

The engine already has the object all three describe. A card cast as another card (S8-25) keeps its own printed values on `Card.CastAs` and carries the other card's on its flat printed fields, so the catalog key, the target clause, the resolution, the layer pass and the wire all read the other card. The record survives a permanent spell resolving (CR 400.7a) and ends with every other move (CR 400.7). What was missing is the moment it is written: S8-25 writes it before a cast, S10-16 in a hand.

## Decision

1. **A spell on the stack can become a copy** (`Game.SpellBecomesCopyForEffect`). The cast-as record is written onto the spell card where it is; a card already cast as another keeps its own values on the record, and a record that was only declared, or lasted until end of turn, becomes the new effect's, which has no end. The stack item's target and mode clauses are re-read from the new catalog key. A permanent spell stays the copy as the permanent (CR 400.7a); any other move ends it, so an instant that became Lightning Bolt goes to the graveyard as itself.
2. **A spell can become a catalog card** (`Game.SpellBecomesCatalogCardForEffect`, CR 707.13's Oracle reference). The card's modes, X and division were choices for the text it no longer has and are dropped. Its targets are kept, in order, in the new clause's slots while there is room (`keptTargetsUnder`); a target the new clause would not allow stays, and the spell does not resolve if all its targets are illegal (CR 608.2b). Its controller is then offered CR 115.7d's "choose new targets" through the existing retarget prompt (`RetargetChooseNew`, optional). A spell left with no target has none to change; it resolves with none.
3. **Kallist's exchange** is the two writes made from values read first: the spell's copiable values, then the chosen permanent's, then the spell becomes a copy of the permanent (decision 1) and the permanent becomes an indefinite copy of the spell's values (`BecomeCopyForEffect`). If the spell has left the stack, its last-known values are used and only the permanent changes.
4. **A branch of an either/or additional cost may name a card the spell becomes** (`AdditionalCost.BecomesForRestOfGame`, an oracle ID). As the spell becomes cast (CR 601.2i), after every cost is paid and before the cast is counted and announced, the spell becomes that catalog card with a record marked `CastAsRecord.RestOfGame`. `castAsAfterMove` never ends such a record, so the card is the other card in every zone for the rest of the game.

`CastAsRecord.RestOfGame` is the only new persisted field (additive, `omitempty`; the snapshot shape is re-recorded). `AdditionalCost.BecomesForRestOfGame` is catalog data. No field of `Game` and no route from `Game` to a func is added, so the closure census does not move. No wire field changes: the client already renders the card a cast-as object is.

## Consequences

- Transcantation, Kallist Rhoka and Banned Eldraine Card can be built Full.
- A saved game read by a binary from before this ADR drops `restOfGame`; a Banned Eldraine Card that then moves would become itself again. It is the same posture as S10-16's `untilEndOfTurn`, and a newer binary restores it.
- An effect that makes a spell another card for a limited time (until end of turn) is not built; no card asks for it.
