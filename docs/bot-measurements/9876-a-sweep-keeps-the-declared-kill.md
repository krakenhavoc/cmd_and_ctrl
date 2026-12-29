# A sweep in its own combat keeps the declared kill (#9876, S75)

2026-12-28 UTC, develop `86e0720c4` plus this change. Switch:
`Config.SweepKeepsDeclaredKill` (`heuristic/sweep_breaks_kill.go`, in `config_lethal.go`; off =
`heuristic-without:SweepKeepsDeclaredKill`). On in `DefaultConfig`, off in `BaselineConfig`.

## Cause

data145's game at seed 14510602 (the `lcc-veloci-ramp-tor, mkc-deadly-disguise,
m3c-eldrazi-incursion, otc-desert-bloom` table, `--rotate`, game 3), round 11. Seat 0 sent
Ulalek (2/5), Eternal Witness (2/1), Oblivion Sower (5/8) and Cayth (4/4) all-in at seat 1,
which was on 12 life with no creatures: 13 into an empty board. Still in the
declare-attackers step it cast Kozilek's Return (`cast wipe (+1.70)`) for the opponents'
small creatures. The 2 damage also killed its own attacking Eternal Witness, 11 got through,
and seat 1 lived on 1 life.

`sweepValueFor` prices what each seat's board loses. It charged the Witness as a 2/1 off the
bot's board, not as the creature that made the declared swing lethal.

## Change

Between the declaration of the bot's attack and combat damage, a sweep is charged
`LethalBonus` for each seat the declared attack kills as the board stands and no longer kills
once the creatures the sweep removes whole are gone: the bot's attackers and the defender's
blockers alike. Before blocks, a seat's untapped creatures block as `unblockedAt` matches
them. After blocks, an attacker a creature blocks deals no damage, even if the sweep kills the
blocker. A sweep that leaves the kill alone, or that opens it by killing the blocker, is
priced as before.

| window of 14510602, round 11, seat 0 | off | on |
|---|---|---|
| declare attackers, after the all-in swing | Kozilek's Return (+1.70) | pass (holds Vile Redeemer) |

Replayed with the switch on, seat 1 dies that round.

## Tests

`sweep_breaks_kill_test.go`: the window before and after blocks, and three boards where the
switch changes nothing (no attacker dies, no kill declared, a blocker already stops the kill).
With the switch forced off, the window test fails.

## Head to head

Two seats with the switch against two without, on data145's 12 precon tables (seeds
14530000 + 100·t, t = 0–11, 4 games a table), each deal played with the policies both ways
round, `--rotate --lockstep --block-grace 0 --turn-budget 40 --oracle-text`, 0 stalls:

| games | switch on | 95% CI | Elo | deals won both ways |
|---:|---:|---|---|---|
| 96 | 48 (50.0%) | 40.2%–59.8% | +0 (−69 to +69) | on 0, off 0, split 48 |

The switch decided no game. It ships on because it removes a clearly wrong decision, which
the unit test pins.

## Against the pin

`boteval strength --tables curated --seeds 4` against pin `7f9090ce8b6f`: develop and the
branch play the same 24 games, 15 / 24 (62.5%, 42.7%–78.8%, Elo +89). The suite is 2799 / 2988
on both, with the same misses and 0 new.
