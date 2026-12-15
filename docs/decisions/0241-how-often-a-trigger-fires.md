# ADR 0241 — How often a trigger fires

**Status:** Accepted · 2026-12-15 · S75 — Agents at the table: a current seat, quieter turns, sharper bots (#6595).
**Numbering:** checked on 2026-12-15 after fetching every remote branch (2,091 refs) and listing `docs/decisions/` on each, as [README.md](README.md#picking-a-number) says. The highest number on any branch was 0240 (`feat/s82-gap12-log-flume`), so this is **0241**.
**Builds on:** ADR 0126 §6 (a declared `Purpose`, catalog data the engine never reads), ADR 0033 §3 (a policy reads the view), #3072 and #3146 (landfall payoffs and `landfallCastValue`), #3165 (creature-enter payoffs), #4979 (lifegain payoffs).

## Context

Six engine permanents in the curated decks were never cast in 30 logged all-heuristic games (#6595): Branching Evolution, Sanguine Bond, Smothering Tithe, Thopter Spy Network, Tribute to the World Tree and Rhythm of the Wild. Their value is what they add every turn, and the bot priced each as a bare permanent (0.80 to 2.00), below the land or creature it could cast instead.

The catalog already says what some triggered rows pay per event (`LandfallPayoff`, `CreatureEnterPayoff`, `LifeGainPayoff`, `DeathPayoff`), and #3146 prices a landfall payoff's cast by the lands the bot expects to put down. Nothing said how often any other row fires, so a row's declared purpose could not be turned into a per-turn yield. Two of the six have no triggered row at all: a replacement that doubles +1/+1 counters (Branching Evolution) and a static that gives riot (Rhythm of the Wild).

## Decisions

1. **A triggered row declares how often it fires.** `Purpose.Fires` (`fires` on the wire) is one of `your_upkeep`, `opponent_draw` (each card an opponent draws), `combat_damage_to_player` (each player the controller's creatures deal combat damage to), `creature_enters` (each creature that enters under its control) and `life_gain` (each life-gain event, CR 119.9). The row's other amounts are what ONE firing does, as printed: Thopter Spy Network's upkeep row is `{fires: your_upkeep, tokens: 1, creature_tokens: 1}`, its combat row `{fires: combat_damage_to_player, draws: 1}`, Smothering Tithe's `{fires: opponent_draw, tokens: 1}`.
2. **Not beside a payoff that already says when.** A row with `DeathPayoff`, `DiscardPayoff`, `LandfallPayoff`, `CreatureEnterPayoff` or `LifeGainPayoff` declares no `Fires`: each of those is already a frequency and a per-event amount. `Fires` is for rows whose per-firing effect those types cannot hold.
3. **Three per-firing fields that no printed amount could carry.** `EnteringCounters` (the +1/+1 counters a `creature_enters` row puts on the entering creature) and `DrawsAtPower` (the row draws for a creature with at least that power and puts the counters on any other: Tribute to the World Tree is `{fires: creature_enters, draws: 1, entering_counters: 2, draws_at_power: 3}`); and `LoseLifeThatMuch` (a `life_gain` row's target opponent loses the life gained: Sanguine Bond and every row built by `WheneverYouGainLifeTargetOpponentLosesThatMuch`).
4. **Two card statics for counters.** `DoublesPlusOneCounters` (Branching Evolution, and Doubling Season's counter half) on a card with a Replacement, and `CreatureEntryCounters` (Rhythm of the Wild's riot: 1) on a card with a Static. Each is the card slot's own, like `LandfallExtraTriggers`.
5. **The guard refuses what nothing reads or cannot be true** (`effects.CheckPurpose`, `checkFires`): `Fires` off a triggered row, of an unknown value, beside a payoff, or on a row that declares nothing one firing does; the per-firing fields off their frequency; the statics off the card or on a card without the engine field they describe.
6. **The heuristic prices the cast by the yield over its next turns.** `engineYieldValue` (`aiseat/heuristic/engine_yield.go`, `Config.PriceEngineYield`) adds what one firing does, in landfall's units, times the firings it expects from now to the end of its second turn after this one (landfall's window): two upkeeps; one draw a turn for each live opponent; combat damage on half of its turns, once it has or will make a creature; the two cheapest creature cards in its hand for `creature_enters`, a doubler and riot; for `life_gain`, its lifelink creatures connecting on half of its turns and the life its own declared rows gain. The arena seats it off as `heuristic-noyield`.
7. **The engine never reads any of it.** Like every `Purpose` field it is not game state, so `SnapshotSchemaVersion` does not move and no fixture changes.

## Consequences

- An engine whose yield the bot can see is cast before a creature when its hand feeds it; one with nothing to feed it is priced as before.
- The expected counts are deliberately rough and on one side of caution (one creature a turn, half the combats). A card whose yield is counted at resolution in a way none of these fields says still declares nothing, as ADR 0126 §6 requires.
- A new frequency is a new constant in `game.TriggerFrequency`, a case in `checkFires` and a case in `firingRowYield`.
