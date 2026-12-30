# #9818: an instant sweep waits for the end step before the bot's turn

bot348, round 11 (A), on develop `27e34fd38` (roll-up 174) and, after a
rebase, `bdc73eec2` (roll-up 176), 2026-12-30 UTC.
Decks come from the `work/s82-cards` dump with its `reversible_card`
printings flattened. Every game is lockstep and rotated, turn budget 40.

## The bad play

look18 (seed 1018106, turn 5): esper-control overloaded Cyclonic Rift in its
own precombat main phase (`cast wipe (+7.73)`), tapping all five lands. It
bounced 13 cheap permanents, most of them cast again the next turn, and
Counterspell, Murder and Mortify went uncast that round. bot285 saw the same
for Evacuation on 3 of its 3 casts.

`HoldInstantRemoval` (`hold_removal.go`, #6596) holds instant removal that
has a pick. A sweep names none, and ADR 0136 §5's held-instants amendment
holds only ramp and draw members of a turn plan. So nothing held the Rift.

## The change

`Config.SweepWaitsForMyUntap` (`sweep_hold.go`) adds a check to
`holdsRemovalUnless`, after the releases that come before
`HoldInstantRemoval`'s own switch (a cleanup discard, a locked turn, a
signature spell's window, …). An instant cast with no target, whose declared
sweep removes an opposing permanent, is held unless one of these is true:

- the window is the end step before the bot's turn, the bot's upkeep or draw
  step, or a step of its own combat after attackers are declared;
- an opponent's item on the stack targets a permanent the sweep takes (as
  `HoldRemovalThroughStack` reads it; with that switch off, any opponent's
  item releases it);
- a creature it takes is in combat with the bot;
- it is the bot's own turn before its attack, and with what the sweep takes
  gone its attackers deal an opponent its life (`unblockedPower`).

A held sweep is a hold card for `holdup.go`, so its mana stays open. It is
cast in the end step before the bot's turn at its own price, because
`LeftoverKeepsWipes` keeps it off the leftover bar. The switch is on in
`DefaultConfig` and off in `BaselineConfig`.

Tests:

- `TestAnInstantSweepWaitsForTheEndStepBeforeMyTurn`: the issue's window cut
  down. The overloaded Rift goes in the bot's own precombat main with the
  switch off, and the bot passes with it on.
- `TestAHeldInstantSweepIsCastWhenItsWindowComes`: the end step before the
  bot's turn, an opponent attacking the bot, and a swing the sweep makes
  lethal each cast it.
- `TestAnInstantSweepStaysHeldOverAnOpponentsUntargetedTrigger`: a Horn of
  Greed draw trigger keeps it held, and a trigger aimed at a creature it
  takes releases it.
- `TestSweepReadsDamageDoublers` is an opponent's precombat main, where
  Kozilek's Return is now held for that opponent's attack. The test is about
  the price, so it now turns this switch off.

## Replay: the issue's table

`esper-control, izzet-spellslinger, mono-blue-artifacts, group-hug`, seeds
28510100–107 (bot285's), `--block-grace 0`, decision log `all`.

| | overloaded Rift in its own main phase | own upkeep | own declare attackers |
|---|---:|---:|---:|
| develop | 4 (28510100 T12, 28510102 T9, 28510104 T9, 28510106 T7) | 0 | 0 |
| this branch | 0 | 2 (the first windows with seven mana open) | 1 |

A first cut also released on any opponent's item on the stack. In the replay
a group-hug Horn of Greed draw trigger then let the overload go in the bot's
own main (seed 28510106, turn 7). The stack rule now reads targets.

## Head to head: `heuristic` against `heuristic-without:SweepWaitsForMyUntap`

`boteval strength --current heuristic --baseline
heuristic-without:SweepWaitsForMyUntap`, two chairs each, every deal in both
seatings.

| run | tables | games | current wins | share (95% CI) | pairs: current / baseline / split |
|---|---|---:|---:|---|---|
| final rule | esper/izzet/artifacts/group-hug; curated A; curated C (seeds 9818100–115) | 96 | 46 | 47.9% (38.2–57.8%) | 2 / 4 / 42 |
| first cut | esper/izzet/artifacts/group-hug; curated A (seeds 9818000–011) | 48 | 25 | 52.1% (38.3–65.5%) | 1 / 0 / 23 |

Both runs are inside noise, with 0 stalls. Strength suite on each run: 2852 of
3038, 0 new misses.

## Against the pin

`boteval strength --seeds 4` (curated tables, 24 games against the pin
`7f9090ce8b6f`), branch rebased on develop `bdc73eec2` (roll-up 176) and
develop itself:

| | games vs pin | share (95% CI) | pairs | suite |
|---|---:|---|---|---|
| develop `bdc73eec2` | 16 / 24 | 66.7% (46.7–82.0%) | 4 / 0 / 8 | 2858 / 3043, 0 new misses |
| this branch | 16 / 24 | 66.7% (46.7–82.0%) | 4 / 0 / 8 | 2858 / 3043, 0 new misses |

The head to head and the replay above were run on develop `27e34fd38`
(roll-up 174), before the rebase.

## Left

The issue's first box is the owner's: whether the bot holds an instant-speed
sweep at all, which extends ADR 0136 §5's question 2. The switch can be
turned off with no other change.
