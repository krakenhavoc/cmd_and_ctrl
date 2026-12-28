# One opponent's boost at Two-Headed Giant (#9871, S75)

2026-12-28 UTC, develop `86e0720c4`. Switch: `Config.TeamDuelBoost`
(`heuristic/team_duel_boost.go`; off = `heuristic-without:TeamDuelBoost`). On in
`DefaultConfig`, off in `BaselineConfig`.

`leaderBoost` and `removalBoost` graded the two players of an opposing 2HG team
against each other: the one the threat model ranked first drew `LeaderBoost`
(1.5), or up to `LeaderBoostMax` (2.0) at twice the other's Score, and the other
drew 1. They share one life and one result (CR 810.1, 810.9), so with the switch
both get the duel's `LeaderBoost`. Free-for-all, Archenemy and Emperor tables are
unchanged (`TestTeamDuelBoostLeavesFreeForAll`).

## Windows

All-heuristic 2HG games, every seat with the switch against every seat without
it, on the same seeds (28920000–07, `--lockstep`), on the otc and lcc precon
tables. 9 of 16 games diverged. The first decision that differs in each:

| table, seed | turn, seat | without | with |
|---|---|---|---|
| lcc 28920001 | 7, seat 1 | Ruinous Intrusion at Thassa, God of the Sea (seat 2, the pair's leader; not a creature) | at Chimil, the Inner Sun (seat 3: uncounterable spells, discover 5 each end step), +6.52 against +5.29 |
| otc 28920002 | 9, seat 3 | Arcane Bombardment casts Embrace the Unknown | casts Abrade at Cazur, Ruthless Stalker |
| otc 28920004 | 5, seat 0 | holds Baleful Mastery (Gonti) for an opponent's turn | casts it at Gonti in the end step |
| otc 28920006 | 5, seat 3 | Mind Stone's draw | Grapeshot at Zulaport Cutthroat |
| lcc 28920007 | 6, seat 2 | passes | Prismari Command: 2 to a player, destroys Amulet of Vigor |
| otc 28920000 | 4, seat 2 | casts Gonti from the command zone | holds Curtains' Call |

The winning team was the same in all 16 games.

## Head to head

`heuristic` ×2 against `heuristic-without:TeamDuelBoost` ×2 at 2HG, the six
precon tables, 16 deals each (seeds 28910000+100·table), both team orders on the
same seeds, `--rotate --lockstep --block-grace 0 --oracle-text --pressure`, turn
budget 40, `GOMAXPROCS=1`. 192 games, all decided, with 0 stalls, 0 rejected
moves and 0 fallbacks.

| | result |
|---|---|
| switch on | **97 / 192, 50.5% (Wilson 43.5–57.5%)** |
| deals won by the same policy in both seatings | 4 on, 3 off, 89 split |

Pressure records, targeted removal aimed at the opposing pair, by how far the
pair's leader (TableThreat Score) leads the other player:

| lead | without: at the leader | with: at the leader |
|---|---:|---:|
| under 1.1× | 29 / 55 (53%) | 21 / 53 (40%) |
| 1.1–2× | 117 / 147 (80%) | 104 / 156 (67%) |
| 2× and over | 24 / 25 (96%) | 19 / 22 (86%) |

The leading player still draws most removal because it has more to remove. The
trailing player's bigger permanents now draw some of it.

## Strength

`boteval strength --tables curated --seeds 4` against pin `7f9090ce8b6f`: the same
24 games with the switch on and off, 15 / 24, 62.5% (42.7–78.8%), Elo +89. The
suite is 2799 / 2988 both ways (judged 2382 / 2571), with 0 new misses. Both are
free-for-all, where the switch does nothing.
