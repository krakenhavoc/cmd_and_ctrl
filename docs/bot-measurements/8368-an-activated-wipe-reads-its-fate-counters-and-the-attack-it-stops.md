# An activated wipe reads its fate counters and the attack it stops (#8368, S75)

This measures `Config.SweepSparesCounter` (`only_keyword_sweep.go`) and
`Config.ActivatedSweepStopsNextKill` (`moves.go`, `sweep_stops_kill.go`). With
both off, the seat is
`heuristic-without:SweepSparesCounter+ActivatedSweepStopsNextKill`. Oblivion
Stone's wipe declares `Sweep.SparesCounter: fate`, and an activated sweep gets
#8077's bonus for the lethal attack it stops
([entry](../bot/8368-an-activated-wipe-reads-its-fate-counters-and-the-attack-it-stops.md)).

## The window

`judged-8ba342f9-1528-s3` is judged83's seed 8383305, round 8. The bot is at 1
life on its own main phase with no creatures. It faces Gisela, a 4/3 and two
3/3s. Its frozen view was given the `spares_counter` the catalog now declares.

| | Oblivion Stone's wipe | Eldrazi Displacer | chooses |
|---|---:|---:|---|
| both off (develop) | +1.93 | +3.08 | Cast Eldrazi Displacer (as in the game) |
| `SweepSparesCounter` only | +6.16 | +3.08 | the wipe |
| `SweepSparesCounter` off, `ActivatedSweepStopsNextKill` on | +1.93 | +3.08 | Cast Eldrazi Displacer (a partial sweep with unnamed survivors is not counted) |
| both on | +31.16 (it stops the attack that kills me next) | +3.08 | the wipe |

The position is no longer a known miss. `suite/issue8368_activated_sweep_test.go`
pins all four rows. `heuristic/activated_sweep_stops_kill_test.go` has two more
pairs:

- A non-partial activated wipe at 1 life against a 3/3 flier that the bot's three
  ground 4/4s can't block: the wipe with the switch on, the commander with it off.
  The switch changes nothing at 30 life, against an indestructible flier, or when a
  reach blocker already holds the flier.
- The bot's 4/4s hold fate counters: the wipe takes only the opponents' fliers with
  `SweepSparesCounter` on, and the commander is cast with it off.

## Games

These are all-heuristic four-seat precon tables, with two seats on and two off.
Each deal was played in both seatings (the same seeds with the contestants
swapped), with `--rotate --lockstep --block-grace 0 --turn-budget 40` and
`GOMAXPROCS=1`, using the flattened `work/s82-cards` dump (35 `reversible_card`
printings flattened, 2,411 art-series rows dropped, 27 doubled names cut). The
branch is stacked on `feat/bot-r11-judged83-1` (develop `f517d34bb`, roll-up 102).
`m3c-creative-energy` holds Oblivion Stone at both tables.

| table | seeds | games | on side wins | Wilson 95% |
|---|---|---:|---:|---|
| `m3c-tricky-terrain, m3c-graveyard-overdrive, m3c-eldrazi-incursion, m3c-creative-energy` | 8368000–011 | 24 | 12 | 31.4–68.6% |
| `m3c-creative-energy, mkc-blame-game, otc-desert-bloom, lcc-blood-rites` | 8368100–111 | 24 | 12 | 31.4–68.6% |
| **both** | | **48** | **24 (50.0%)** | **36.4–63.6%** |

- No deal was won by the same side in both seatings: all 24 split. 0 stalls.
- 22 of 24 deals played the same game in both seatings.
- The two that changed (8368107 and 8368111) were won by the same deck either way,
  in a different number of turns. On 8368107 the Stone's deck activated its rows 5
  times with the switches off and 2 times with them on.

The switches are kept because they remove a clear mistake (the window) and change
nothing else measured.

## Strength against the pin

`boteval strength --seeds 4 --parallel 1` against `heuristic-pinned` (`7f9090ce8b6f`):

| | `feat/bot-r11-judged83-1` | branch |
|---|---|---|
| games | 15 / 24, 62.5% (42.7–78.8), Elo +89, pairs 5 (4/1) / 7 split (judged83's figure) | 15 / 24, 62.5% (42.7–78.8), Elo +89, pairs 5 (4/1) / 7 split, 0 stalls |
| suite | 2689 / 2896, 207 known misses, 0 new | 2690 / 2896, 206 known misses, 0 new |
