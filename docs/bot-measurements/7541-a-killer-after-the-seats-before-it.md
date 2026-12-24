# A killer after the seats before it (#7541, S75): tried, not kept

`crackBackThreat` counts an opponent as a killer only when its swing alone
kills the bot from its full life. The bot32 audit had two games where a later
seat killed the bot after an earlier one had hit it (seed 7600503, round 10:
17 to 11, then 12 more; seed 7600506, round 8: 15 to 4, then an all-in), each
time just after the bot attacked with a creature that could have blocked.

**What was tried.** A switch, `CrackBackInTurnOrder`: an opponent also counts
as a killer when its swing covers the bot's life less the expected damage of
the opponents who attack before it in turn order. A swing's expected damage is
1/n (n = live opponents, the share the crack-back already uses) of what gets
past the blockers at home, at most the bot's life. Poison was counted the same
way against the poison budget. An opponent whose combat was already over this
turn cycle added nothing. No new constant. It applied wherever
`crackBackThreat` is read.

A board built from seed 7600503's description (17 life, two 6/6 fliers in the
next seat, 13 ground power in the last) kept the blocker home with the switch
on and attacked with it off. With the two seats exchanged it attacked. The
audit games themselves were not replayed: they were played on another commit
and another card dump.

**Games.** Develop `639a9ca08` plus the change against
`heuristic-without:CrackBackInTurnOrder`, `boteval strength --no-suite`,
lockstep, both seatings, the Scryfall default cards of 2026-12-23 with
`reversible_card` printings flattened, Wilson 95% intervals.

| tables | seeds | games | on / off / draw | share of decided games | deal pairs with a different game |
|---|---|---:|---|---|---:|
| curated (3) | 7541000–7541003 | 24 | 12 / 12 / 0 | 50.0% (31.4–68.6) | 2 of 12 |
| wide (2) | 7541100–7541103 | 16 | 6 / 6 / 4 | 50.0% (25.4–74.6) | 0 of 8 |
| otc-most-wanted, blc-animated-army, lcc-blood-rites, mkc-deadly-disguise; lcc-veloci-ramp-tor, blc-family-matters, golgari-reanimator, atraxa-superfriends (the audit's tables) | 7541200–7541207 | 32 | 16 / 16 / 0 | 50.0% (33.6–66.4) | 0 of 16 |
| precon (6) | 7541300–7541303 | 48 | 24 / 24 / 0 | 50.0% (36.4–63.6) | 0 of 24 |
| **all** | | **120** | **58 / 58 / 4** | **50.0% (41.0–59.0)** | **2 of 60** |

"A different game" is a pair whose two seatings ended with another winning deck
or in another round. The four draws are two wide deals that stalled in both
seatings, so the switch did not cause them: one on Liliana, Dreadhorde
General's −9 (#7521), the other after 11 minutes, past the 10-minute wall clock, on a busy
machine.

**The decisions it changed.** The curated, audit and precon runs also asked
each window of a fresh policy with the switch on and one with it off. The rule
counted another killer in about 200 windows (both seatings of 52 deals) and changed
the move in 3 distinct ones, each time from an attack to a pass. None helped:

| deal | the attack held back | with the attack | with the pass |
|---|---|---|---|
| curated table 2, 7541003, round 7, seat 0 (mono-white-weenie) on 30 | Lyra Dawnbringer | won in round 8 | lost; wubrg-dragons won in round 10 |
| curated table 3, 7541001, round 7, seat 0 on 6 | a wide swing with Stonecoil Serpent, 10 through | took a seat from 11 to 2; lost, the last seat out | lost, the first seat out |
| audit table 2, 7541201, round 8, seat 1 on 5 | Deeproot Historian at Kiora | dead before its next turn | dead before its next turn |

One changed decision forks the rest of a game, so the Lyra deal does not prove
the pass was wrong. The strength report shows it as a split pair, because the
last two seats were on the same side.

**Strength suite.** 2161 of 2635 with the switch on and off, no new miss. The
rule counted another killer on 13 positions and changed no move or price on
any of them.

**Why it was dropped.** It meets the no-regression bar, but only because it
almost never acts: 3 decisions in 52 deals, none on the precon tables, none
better for it. The games can't show a small effect, and nothing here points to
a gain. Two versions of this issue's model have now been level: the open-seat
share (80 / 80 over 160 games, in the issue) and this one.
