# Removal cast below its best pick (#6767, S75)

Five switches, all on by default and off in `BaselineConfig()`:

- `ExilesSetOffNoDeaths` (`kill_drains.go`): a spell declared to remove by
  exile is charged no death drain.
- `AnswerGraveyardKill` (`stack_graveyard_kill.go`): a permanent that kills
  the bot as the stack exiles its controller's graveyard is priced as lethal,
  and removal at it is not held.
- `PlanSweepBeforeLoot` (`plan_sweep.go`): a sweep goes before the draw that
  may discard it.
- `PunisherKeepsBestPick` (`waitmain.go`): removal is not spent on a draw
  punisher in the upkeep while the same card's better pick waits for the main
  phase.
- `BestPickAtWalkers` (`held_pick.go`): an attacker at the bot's planeswalker
  is weighed against the card's best pick, as one at the bot already was. It
  was added last and has unit tests only: no arena games, and no suite
  position holds the window.

Strength suite: 2142 before, 2143 after. `judged-b172030a-1662-s1` is the gain,
and `ExilesSetOffNoDeaths` is what fixes it.

## How often a removal card is cast 1.5 or more below its best pick

28 games of four default heuristics, lockstep and rotation, full decision log,
before `PunisherKeepsBestPick` existed. The counter compares the cast with the
same card's highest price in that window.

| decks | seeds | games | removal casts | 1.5 or more below |
|---|---|---:|---:|---:|
| esper-control, izzet-aggro, mono-black-aristocrats, simic-ramp | 6767010–13, 6767020–23, 6767030–33, 6767040–43 | 16 | 110 | 6 |
| dsc-death-toll, m3c-creative-energy, mkc-deadly-disguise, blc-peace-offering | 6767010–13, 6767020–23, 6767030–33 | 12 | 47 | 3 |
| all | | 28 | 157 | 9 (5.7%) |

Of the nine, two are lethal lines (the weaker pick wins the game) and six
remove a creature attacking or blocking in that combat, whose price does not
count the damage it saves. Those six were not judged one by one. The ninth is
Beast Within at Scrawling Crawler (+2.56) in the bot's own upkeep over Drowner
of Hope (+4.29). `PunisherKeepsBestPick` was written for it, and on the
replayed record the bot now waits for the main phase.

The earlier figure, 49 windows in 111 lost games, counted lost games only and
is not directly comparable. Two of the game logs hit the size cap and dropped
301 and 322 records late in the game, so a few windows were not counted.

## Head to head

`boteval strength --no-suite --seeds 16`, the curated tables, lockstep and
rotation, no stalls.

| run | seeds | games | result |
|---|---|---:|---|
| today against `heuristic-without:AnswerGraveyardKill+ExilesSetOffNoDeaths+PlanSweepBeforeLoot` | 6767000–6767015 | 96 | 48 / 48, 50.0% (40.2–59.8), Elo +0; every table 16 / 16 |
| holding a card for its best pick (an uncommitted switch) against today | 6767500–6767515 | 96 | 48 / 48, 50.0% (40.2–59.8), Elo +0; pairs 1 / 1 / 46 split |

The first run cannot show anything about the switches: the boards they change
are rare. `PunisherKeepsBestPick` was not in it and has no games of its own.
The second is the re-measure asked for since #6869. Holding no longer loses as
it did in #6800 (66 / 78, 45.8%), but it does not gain either, so the bot still
casts at the best pick.
