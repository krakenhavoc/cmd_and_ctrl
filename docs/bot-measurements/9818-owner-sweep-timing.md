# #9818: when a held instant sweep goes early (owner decision, 12-30)

own-rift, round 11 (A, R209, owner priority), on develop `e017c40f1` (roll-up
190), 2026-12-30 UTC. Decks come from the `work/s82-cards` dump with its
`reversible_card` printings flattened. Every game is lockstep and rotated, turn
budget 40.

## The change

bot348's `SweepWaitsForMyUntap` ([9818-an-instant-sweep-waits-for-my-untap.md](9818-an-instant-sweep-waits-for-my-untap.md))
holds an instant-speed sweep for the end step before the bot's turn. The owner's
decision keeps that default and adds two reasons to cast it earlier. Both are in
`sweep_hold.go` and recorded as ADR 0136's amendment of 2026-12-30:

- `Config.SweepReleasesWhileCountersTapped` (owner (a)). In an end step, the sweep
  goes when every opponent that could counter it (a card in hand, and a deck that
  may be blue or has countered something) has no counter it can cast now
  (`counterChance`). The seat whose turn comes next must also be one of them: it
  untaps before the window the sweep waits for.
- `Config.SweepHoldsMinorAttacks` with `SweepAttackLifeShare` 0.25 (owner (b)). In
  an opponent's turn, an attack lets the sweep go only when it is significant: the
  combat damage the sweep stops is at least a quarter of the bot's life, or the
  attack is lethal (by life or by commander damage) and stops being lethal, or the
  attackers it takes would remove one of the bot's planeswalkers or battles. Before
  this, any attack by a creature the sweep takes let it go.

Tests (`sweep_hold_owner_test.go`, which passes with `-count=20`):

- `TestAHeldSweepWaitsThroughAMinorAttack`: one 4/4 at a bot on 40 keeps the Rift
  (it goes with the switch off). Three 4/4s, or one 4/4 at a bot on 4, cast it.
- `TestAHeldSweepGoesForAnAttackThatTakesMyWalker`: one 4/4 at a 3-loyalty walker
  casts it. At 9 loyalty it doesn't.
- `TestAHeldSweepGoesWhileTheCountersAreTappedOut`: at seat 1's end step with seat
  2 next and every opponent tapped out, it goes. Blue open at seat 2 or seat 3, a
  main phase, or the switch off keeps it.
- `TestAHeldSweepWaitsWhenNoSeatCanCounter`: with every opponent's commander red,
  nothing is gained by going early, so it waits.

## What fires

These counts come from an instrumented build that wasn't committed: all four seats
heuristic, `esper-control, izzet-spellslinger, mono-blue-artifacts, group-hug`,
12 games from seed 28510100. The minor-attack rule held **Aetherize** (attackers
only) in 21 windows, across 4 attacks, and released it in 7 windows for 2 big
attacks. The counter release didn't fire: it needs every blue seat tapped out at
an end step, and that is rare.

## Head to head: `heuristic` against `heuristic-without:SweepHoldsMinorAttacks+SweepReleasesWhileCountersTapped`

| run | games | current wins | share (95% CI) | pairs: current / baseline / split |
|---|---:|---:|---|---|
| curated, seeds 9818300–307 | 48 | 24 | 50.0% (36.4–63.6%) | 0 / 0 / 24 |
| the issue's table (esper, izzet, artifacts, group-hug), seeds 28510100–107 | 16 | 8 | 50.0% (28.0–72.0%) | 0 / 0 / 8 |

0 stalls. Suite: 2881 of 3067, 0 new misses.

## Against the pin

`boteval strength --seeds 4 --turn-budget 40`, curated tables:

| build | vs pin | pairs | suite |
|---|---:|---|---|
| develop `e017c40f1` | 15 / 24 (62.5%, Elo +89) | 3 / 0 / 9 | 2881 / 3067 |
| this branch | 15 / 24, all 24 games the same as develop | 3 / 0 / 9 | 2881 / 3067 |

Every deal split, so the games can't show a gain. The change makes the decisions
the owner asked for, and it costs nothing measurable. The runs used
`--no-tally`, so no tally file was written.
