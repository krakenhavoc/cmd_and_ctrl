# ADR 0237 — Characteristics that hold in every zone

**Status:** Accepted · 2026-12-08 · S82 — Card coverage: sets outside Standard, newest first ([#6479](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6479), seam S10-01 of `s82/GAP10PLAN.md` on `work/s82-cards`; owner answers Q27 (a) and Q28 (b) of 2026-12-08).
**Numbering:** checked on 2026-12-08 after `git fetch` of every head, with the loop in [README.md](README.md#picking-a-number) over `docs/decisions/` on all 2,055 remote branches. `develop` ends at 0234, `feat/s82-seam10-12-underneath` holds 0235 and `feat/s82-seam10-13-counters-2` holds 0236, so this is **0237**.
**Builds on:** [ADR 0232](0232-vanguard-as-a-table-option.md) and seam S9-07's deck-building choices (`deck/deck_choices.go`), the copy grants of `game/copy_grants.go` (CR 707.9a), the cast-as permissions of seam S8-25 (`game/cast_as.go`), ADR 0041 P3 (the closure ratchet) and #522 (snapshots additive within a version).

---

## Context

Six Un and playtest cards describe characteristics that are the card's in every zone, not only on the battlefield, and two more joined them under owner answers Q27 and Q28:

- **Awestruck Cygnet:** "As long as this card's intensity is 3 or more, it has base power and toughness 4/4, has flying and vigilance, and is named Radiant Swan." A static says what the card is in a hand, a library and on the stack, and its own trigger reads the name.
- **Built Bear, Your Favorite Missing Character, The Faction Dragon:** a choice made while building the deck sets the card's mana cost, power and toughness, keywords, name, colours, creature types or an ability.
- **Enolc, Perfect Clone:** one of two partner commanders is a copy of the other in every zone; in the 99 it may be cast as a copy of one of its owner's commanders.
- **Valko Indorian, Researcher:** "Artifacts and enchantments you own everywhere become both types."

## Decision

1. **A card's own conditional characteristics are catalog data** (`effects.Spec.AllZonesSelf`, `game.AllZonesSelf`): a condition (a minimum intensity) and a name, keywords and a base power and toughness. On the battlefield `effects.Register` builds the card's statics on itself (layers 3, 6 and 7b), so the layer pass orders them and an ability removal takes them. Off the battlefield `effectiveOf`, `NamesOf` and the keyword walk apply the record, before the card's perpetual changes; a card that has lost its abilities has none. Nothing is persisted; it is not a copiable value.
2. **A deck-building choice that is the card is written onto the seated card's printed values** (`deck/deck_choices_seat.go`, `deckChoiceRule.seat` and `identity`): the name, colours, type line, mana cost, power and toughness, keywords, and granted ability bundles (`Card.GrantedAbilities`, the copiable grants of CR 707.9a). They are the card in every zone and are copied by a copy effect; the snapshot carries them as it always carried printed fields. Free text is limited to Your Favorite Missing Character's name, written by its owner in the deck list before the game: letters and spaces, at most 30 characters (Q28 (b)).
3. **A partner commander that is a copy of the other is seated as that copy**, its name kept (CR 707.9b), since both commanders are known before the game.
4. **A card may carry a cast-as permission about itself** (`CastAsPermission.Self`, `game/cast_as_self.go`), reaching only that card, never another object's; `CastAsYourCommander` offers its owner's commanders by name.
5. **Valko's sentence is the zone layer step's** (layer-4 statics with `AffectsZones`, `game/zone_layers.go`); its Rulebreaker clause is read by `deck/rulebreaker.go`.

No field of `Game` and no route from `Game` to a func is added; no snapshot shape changes.

## Consequences

- Banned Eldraine Card (a pay-one-of-N additional cost that picks a card, then a copy effect on a spell, a sorcery becoming a creature or land card, for the rest of the game in all zones) and Kallist Rhoka (a copy effect made while it is a spell that carries to the permanent, and a simultaneous two-way exchange of copiable values) need copy effects this ADR does not provide, and stay out.
- A choice is per card name in a deck list, as S9-07's are: two Built Bears in one deck are circled alike.
