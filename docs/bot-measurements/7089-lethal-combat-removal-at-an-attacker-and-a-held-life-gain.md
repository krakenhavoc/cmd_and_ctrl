# Lethal combat: removal at an attacker and a held life gain (#7089, #7087, S75)

`Config.CreditAttackerRemoval` (#7089) credits a pick that takes an
attacker out of combat with `shieldLethalSave` when, blocks known, the
combat damage coming at the bot kills it and without that attacker does
not. `Config.DrawSavesFromLethal` (#7087) releases a draw instant held for
the end step, and credits it the same, when its declared X life gain
(`Purpose.GainLifeX`, new: Sphinx's Revelation, Overrule) keeps the bot
alive through that damage. `attacker_save_test.go` pins 55705 B's Rapid
Hybridization (`heuristic-noattackersave`) and 52014 A's Revelation
(`heuristic-nolifesave`).

Develop `7e6c6e377` plus this change, 2026-12-21 UTC, the mixed tables
M1–M8 of #3615 round 12 as explicit `--tables` lineups, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened,
lockstep, rotation, turn budget 60, Wilson 95% intervals, no stalls:

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-instantspendsheld` | 100000–100007 | 128 | 64 / 64, 50.0% (41.5–58.5), Elo +0 | 0 / 0, 64 split |
| head to head against `heuristic-freerowsinks` | 100100–100103 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0 | 1 / 1, 30 split |
| `boteval strength` against the pin | 100200–100203 | 64 | 36 / 28, 56.2% (44.1–67.7), Elo +44 | 9 current, 5 pinned, 18 split |
| develop against the pin, same deals | 100200–100203 | 64 | 37 / 27, 57.8% (45.6–69.1), Elo +55 | 10 / 5, 17 split |
| strength suite | | 1040 positions | 926, the same as develop, no new miss | |

Against the pin 63 of 64 games have develop's winner (62 the same turn);
M1 seed 100202, first seating, went to the pin. A held draw or flash
creature is left out of `InstantKeepsHeldMana`: priced at its whole cast,
it made two end-step wipes wait (`counted-sweep-1d55e848-1303-s3`,
`counted-sweep-5b90cd0c-1019-s1`). The windows are rare and the games
cannot tell; the switches are kept for the clearly wrong spends they
remove.
| head to head against `heuristic-noattackersave` | 100100–100103 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0 | 0 / 0, 32 split |
| head to head against `heuristic-nolifesave` | 100100–100103 | 64 | 31 / 33, 48.4% (36.6–60.4), Elo −11 | 0 / 1, 31 split |
| `boteval strength` against the pin | 100200–100203 | 64 | 37 / 27, 57.8% (45.6–69.1), Elo +55 | 10 current, 5 pinned, 17 split |
| develop against the pin, same deals | 100200–100203 | 64 | 37 / 27, the same; every game the same winner and turn | 10 / 5, 17 split |
| strength suite | | 1040 positions | 926, the same as develop, no new miss | |

The one deal `heuristic-nolifesave` won both ways (M7 seed 100103), played
alone with the switch on and with it off, gives the same winners on the
same turns. The windows are rare and the games cannot tell; the switches
are kept for the deaths they remove.
