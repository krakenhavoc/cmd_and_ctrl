# A trampler kills a planeswalker past its blockers (#9180, S75)

2026-12-27 UTC, develop `dbc15839b` plus the branch. Switch:
`Config.TramplersKillWalkers` (`heuristic/attack_walker_trample.go`, in
`config_attack.go`; off = `heuristic-without:TramplersKillWalkers`). On in
`DefaultConfig`, off in `BaselineConfig`. What it does:
[bot/9180](../bot/9180-a-trampler-kills-a-planeswalker-past-its-blockers.md).

## The issue's game

blc precon table, seed 9100100, round 6, seat 0. The board replayed as reported.

| | Kalonian Hydra goes at | after |
|---|---|---|
| switch off | the player on 29, on an attrition plan | Elspeth −3 destroys it next turn |
| switch on | Elspeth, Sun's Champion on 4 loyalty (+4.52) | Elspeth and two Soldiers die, the Hydra lives |

The window is strength position `judged-56f760f3-1124-s0`.

## Games

| run | result |
|---|---|
| `strength --no-games` | 2769 / 2960, 0 new misses; the added position is met with the switch on and missed with it off |
| on against off, blc precon table, seeds 9100100–9100123, 48 games | 25 / 48, 52.1% (95% CI 38.3%–65.5%); 21 of 24 deals split |
| on against off, curated and wide tables, seeds 9180000–9180007, 80 games | 38 / 80, 47.5% (36.9%–58.3%); 38 of 40 deals split |
| `strength`, curated, against the pin, seeds 1000–1023, 144 games | 93 / 144, 64.6% (56.5%–71.9%), +104 Elo |

**No strength difference shows**, and samples this small would show only a large
one. Over the 128 games on against off the switch won 63.

The two deals that did not split in the second run (seeds 9180001 and 9180004,
the wide table with `atraxa-superfriends`) both went to the side without it, so
that table's first five deals were replayed with every use of the rule logged. In
the first version a trampler that a deathtouch block would kill hid the price of a
gang attack (#7332); that is fixed, and the table above is of the fixed version.
The attacks the rule favours there read as right: Mossborn Hydra 8/8 at Garruk on
3 past one blocker, Atraxa at Lord Windgrace on 2. Both deals still go to the side
without the switch, which on two deals is not evidence either way.
