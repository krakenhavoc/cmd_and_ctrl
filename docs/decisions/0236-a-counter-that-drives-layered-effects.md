# ADR 0236 — A counter that drives layered effects

**Status:** Accepted · 2026-12-08 · S82 — Card coverage: sets outside Standard, newest first (#6479, GAP10 seam S10-13).
**Numbering:** checked on 2026-12-08 after fetching every remote branch (2,050 refs) and listing `docs/decisions/` on each, as [README.md](README.md#picking-a-number) says. The highest number on any branch was 0234, and `feat/s82-seam10-12-underneath` takes 0235, so this is **0236**.
**Builds on:** [ADR 0101](0101-keyword-counters.md) (a counter's CR 613.7c timestamp), [ADR 0083](0083-token-abilities.md) (abilities filed under a synthetic catalog key), [ADR 0093](0093-abilities-granted-to-other-permanents.md) (ability grants), ADR 0041 P3 (the closure ratchet).

## Context

Wrath of Sod (cmb2): "Put a manabond counter on all creatures. (They lose all other abilities and become lands with '{T}: Add one mana of this card's color.')" The effect is the counter's: the sorcery is gone once it resolves, and it is not an ability of the permanent, so "loses all abilities" does not end it. It applies to whatever permanent has the counter, for as long as it has one (the owner's Q27 (a) reading), as a keyword counter's ability does.

Counters are a map of kind to count, and the only kinds with an effect of their own were the keyword and base-P/T kinds the engine knows by name.

## Decisions

1. **Effects filed under the counter's kind.** A counter kind's effects are ordinary `StaticAbility` values filed in the catalog under `game.CounterKey(kind)` (`"counter:manabond"`), the way a token's are filed under its token key; `effects.RegisterCounterStatics` files them and any bundle they grant. No hook and no `Game` field is added: the layer pass reads them through the `CatalogStaticAbilities` hook it already has, so the closure census does not move.
2. **Gathered per permanent.** The layer pass's static gather adds, for each battlefield permanent, the effects of every counter kind on it that has some (`counterStaticEffectsOf`), with that permanent as their source. Each effect's `AppliesTo` names the bearer (`effects.ThisPermanentOnly`).
3. **The counter's timestamp.** A counter kind with effects is stamped on placement as a keyword counter is (`Card.CounterStampedAt`, CR 613.7c), and its effects sort at that stamp.
4. **The manabond counter**: layer 4 sets the card types to Land with no subtypes and removes all abilities; layer 6 grants "{T}: Add one mana of this card's color" (marked `ContinuesAfterRemoval`, the later-layer half of the same effect). The mana is any one of the permanent's colours, or {C} for a colourless one (Q27 (a); docs/rulings/un-readings.md).

## What this does not decide

Two other S10-13 cards need counters that are not one kind each, which this shape does not give: Oozeavite's "a vigilance, reach, trample, and hexproof counter ... These are also +1/+1 counters" (a counter that is two kinds for every reader: the many kind-specific "+1/+1 counter" readers, CR 704.5q, proliferate, counting and moving), and Takesies // Backsies' "Until end of turn, treat all counters as -1/-1 counters" (every counter read as another kind by every reader, with each counter's own kind kept for after the turn). Both need counters with identity, a model change across counters, the snapshot and the wire; they are left out until that is decided.
