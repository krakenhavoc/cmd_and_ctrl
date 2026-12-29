# #9786: the wide swing sees a gang in which every blocker dies

data143, round 11 (A, data lane), on develop `b0e0ebc8f` (#9736), 2026-12-28 UTC.
Decks come from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened to their front face. Every game is lockstep and rotated.

## The bad play

Seed 14310102, turn 5. The Master of Keys (4/4, flying) is declared at a seat
with four untapped 2/2 Squirrels. Aminatou, Veil Piercer (2/4, the bot's
commander) joins it as "a swing of 2 at a seat with fewer blockers, 6 through".
Three Squirrels block Aminatou. It kills one and dies.

`anchoredGang` (`race_gang.go`) built each gang round a blocker that survives
the attacker's damage alone, so it never found a gang like this. The new switch
`Config.GangWithoutSurvivor` (`gang_without_survivor.go`) fixes it. When no
single blocker kills the attacker, the wide swing's model may also take the
cheapest gang of two or more that does. That gang comes from `gangJoinUnder`
from nothing, which is what the single attacker's price (`GangAwareAttacks`)
already reads. The race's model is unchanged. With the gang there too,
`TestRaceLeavesTheSoldiersTheirBlockersEatHome` sent the whole board of
Soldiers, and two more suite positions missed.

On a replay of seed 14310102, Aminatou goes at seat 3 instead ("blockers can't
profit").

## Audit games (64)

There were 16 tables at seeds 14310000 + 100·t (t = 1…16), 4 games each:
8 four-seat Commander tables and 8 heads-up tables. The precons were drawn by
a seeded shuffle (seed 143). Settings were `--block-grace 0`, turn budget 40,
`--oracle-text`, `--pressure` and decision log `all`.

Results: 0 stalls, 0 draws, 0 rejected moves and 0 fallbacks across 89,251
decisions. Every game was decided.

I matched every wide-swing member that then took two or more blockers. There
were 34 cases in 23 games. Nine of them were commanders.

## Head to head: `heuristic` against `heuristic-without:GangWithoutSurvivor`

Each run was `boteval strength --no-suite`, every deal played in both seatings
(two chairs each).

| tables | seeds | current / baseline | share (Wilson 95%) | Elo (95%) | pairs (current both / baseline both / split) |
|---|---|---|---|---|---|
| 4 precon tables from the audit | 14320000–07 | 31 / 33 | 48.4% (36.6–60.4) | −11 (−95 to +73) | 1 / 2 / 29 |
| curated | 14330000–07 | 21 / 27 | 43.8% (30.7–57.7) | −44 (−141 to +54) | 1 / 4 / 19 |
| curated | 14330008–23 | 48 / 48 | 50.0% (40.2–59.8) | +0 (−69 to +69) | 1 / 1 / 46 |
| **all** | | **100 / 108** | **48.1% (41.4–54.8)** | **−13 (−60 to +34)** | **3 / 7 / 94** |

The precon tables were:
- dsc-endless-punishment, blc-family-matters, blc-animated-army, dsc-miracle-worker
- dsc-death-toll, dsc-miracle-worker, blc-peace-offering, otc-quick-draw
- m3c-eldrazi-incursion, blc-squirreled-away, lcc-ahoy-mateys, mkc-revenant-recon
- blc-squirreled-away, otc-desert-bloom, lcc-blood-rites, lcc-veloci-ramp-tor

The result is inside noise. The switch ships on because it removes a clearly
wrong decision, which the unit test pins.

## Against the pin

`boteval strength --tables curated --seeds 8 --seed 14340000` against pin
`7f9090ce8b6f`: 29 / 48, 60.4% (46.3–73.0), Elo +73 (−26 to +173). Pairs were
7 / 2 / 15 split. That is develop's usual figure.

Suite: 2794 / 2983. One position flips each way, so there are no unexplained
misses:
- `judged-5c65e057-663-s1` (Omo's attack) now passes, and its known-miss file
  is deleted.
- `judged-803b5d9b-1387-s1` is a new known miss. The judge read single blocks
  only, but four untapped 1/1 Myr gang-kill Satoru Umezawa (2/4).

## Games tally

The games tally has 320 games on the branch: the 64 audit games and 256
measurement games. A 4-game replay was run with `--no-tally`.
