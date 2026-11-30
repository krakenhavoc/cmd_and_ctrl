# ADR 0230 — One object per slot in multi-player slot choices

**Status:** Accepted · 2026-11-30 · S82 — Card coverage: sets outside Standard, newest first. **Decided by:** the owner, 2026-11-30, for the question in `s82/skipped.json` (group `multi-player-slot-choices`): "follow the official rulings for whether one object may fill more than one slot … if you cannot reach them, build one object per slot."
**Issue:** [#5458](https://github.com/krakenhavoc/cmd_and_ctrl/issues/5458) (S82 umbrella); the cards' set issues [#5557](https://github.com/krakenhavoc/cmd_and_ctrl/issues/5557), [#5564](https://github.com/krakenhavoc/cmd_and_ctrl/issues/5564), [#5615](https://github.com/krakenhavoc/cmd_and_ctrl/issues/5615) and [#5637](https://github.com/krakenhavoc/cmd_and_ctrl/issues/5637).
**Numbering:** checked on 2026-11-30 after `git fetch --all --prune`, with the loop in [README.md](README.md#picking-a-number) over `docs/decisions/` on all 1396 remote branches. The highest number on any branch is 0229 (`feat/s82-seam-ante-exchange-ownership`, this same S82 pass), so this is **0230**. Its README index row is left for the roll-up that merges both, so the two rows do not conflict.
**Builds on:** ADR 0175 (the ordered per-seat collector, `ChoosePermanentsInOrderKeyedForEffect`), the keyed choose_cards prompt and its registered set rules, and the Cataclysmic Gearhulk / Liliana keep-sets (`effects/keep_one_of_each_type.go`), which this does not change.

---

## Context

Four cards ask each player for one object per category and resolve the choices together:

- **Grenzo's Rebuttal:** "Starting with you, each player chooses an artifact, a creature, and a land from among the permanents controlled by the player to their left. Destroy each permanent chosen this way."
- **Release** (Catch // Release): "Each player sacrifices an artifact, a creature, an enchantment, a land, and a planeswalker of their choice."
- **Noxious Vapors:** "Each player reveals their hand, chooses one card of each color from it, then discards all other nonland cards."
- **Raiding Party:** "Each player may tap any number of untapped white creatures they control. For each creature tapped this way, that player chooses up to two Plains. Then destroy all Plains that weren't chosen this way by any player."

The question the cards leave open is whether one object may fill several slots: an artifact creature as both "an artifact" and "a creature", a multicoloured card as several colours. The owner asked for the official rulings to be followed. **They could not be read:** this session's network refused api.scryfall.com (both a direct request and the fetch tool), so the owner's fallback applies.

From the pinned rules:

- **CR 101.4.** "If multiple players would make choices and/or take actions at the same time, the active player … makes any choices required, then the next player in turn order (usually the player seated to the active player's left) makes any choices required, followed by the remaining nonactive players in turn order. Then the actions happen simultaneously."
- **CR 105.2.** An object can be one or more of the five colours.

## Decision

1. **One object per slot.** Each slot is filled by a different object. An artifact creature is the artifact or the creature, not both; a white-blue card fills the white slot or the blue one. `game.FillsDistinctSlots(picked, slots)` (`game/slot_choice.go`) accepts a pick when every picked object can be given a different slot it fits (a bipartite matching).
2. **As many slots as can be filled.** A player makes every choice the effect requires (CR 101.4), so the pick must be exactly as large as the most slots the candidates can fill with different objects (`game.MaxDistinctSlotFill`); the prompt's bounds are that number, and a player who can fill none is not asked. A pick of exactly the whole candidate set is forced and the ordered collector answers it.
3. **The prompts are the existing ones.** Permanents are chosen through the ordered per-seat collector (one `choose_cards` per seat, its set rule registered with `effects.RegisterSlotLegRule`, an on-disk key per card); a hand through the keyed `choose_cards` prompt with a registered set rule. No new prompt kind, no protocol or client change: the question names the slots and the engine refuses a pick that does not fill different ones.
4. **Who chooses, and in what order.** "Starting with you" is turn order from the caster; "each player" is APNAP (CR 101.4). "The player to their left" is the next player still in the game in the table's base seat order (`effects.PlayerToTheLeftOf`), the seat CR 101.4 calls "usually the player seated to the active player's left", whatever direction turns are passing in.
5. **The actions happen together.** Grenzo's Rebuttal destroys everything chosen in one event; Release sacrifices everything chosen in one exit; Raiding Party taps the chosen creatures, then asks for the Plains (up to two per creature tapped, each Plains once per player) and destroys every Plains no player chose at once; Noxious Vapors collects every player's choice before any discard and then discards in APNAP order.

## Consequences

- Grenzo's Rebuttal, Catch // Release, Noxious Vapors and Raiding Party ship `Full`.
- If the rulings, once read, let one object fill several slots for any of these cards, the change is that card's slot rule (or a `MaxDistinctSlotFill` that counts an object once per slot it fits) and an amendment here.
- One engine file (pure functions), seven on-disk keys (three slot rules, three run continuations, one tail), one token row (`4/4 red Ogre`). No snapshot field, no closure-census line.
