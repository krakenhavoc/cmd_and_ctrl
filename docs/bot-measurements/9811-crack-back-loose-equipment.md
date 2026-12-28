# The crack-back reads loose Equipment (#9811, S75)

`Config.CrackBackEquips` (`crack_back_equips.go`; off =
`heuristic-without:CrackBackEquips`) is on in `DefaultConfig` and off in
`BaselineConfig`. The field is in `config_block.go`, after
`CrackBackTeamGrowth`. It came out of look18's audit in the #8362 look-ahead
series: when the bot goes all in, does it read what an opponent can do on its
next turn?

**What changes.** An opposing seat's Equipment that is unattached, or left on
a creature the crack-back doesn't count, counts in that seat's next swing. It
goes onto the seat's best attacker while the seat's next-turn mana pays the
equip costs. Only the battlefield is read, which every seat sees. Before the
change, in seed 1018206 on turn 11 (develop `b0e0ebc8f`), wubrg-dragons on 5
life committed a race on "crack-back 4 < my 5". Beside Aurelia it had missed
an unattached Loxodon Warhammer, and it died to it the next turn.

**Head to head.** `boteval strength --baseline heuristic-without:CrackBackEquips
--no-suite`, on develop `b0e0ebc8f` plus this change: lockstep, rotation, turn
budget 60, each deal in both seatings.

| tables | games | switch on wins | share (95% CI) | Elo | deals won by one side in both seatings | stalls |
|---|---:|---:|---|---|---:|---:|
| curated, seeds 1000–1023 | 144 | 73 | 50.7% (42.6–58.7) | +5 (−52 to +61) | 1 of 72 (on 1, off 0) | 0 |
| precon, seeds 1000–1007 | 96 | 47 | 49.0% (39.2–58.8) | −7 (−76 to +62) | 1 of 48 (on 0, off 1) | 0 |
| **all** | 240 | 120 | 50.0% | +0 | 2 of 120 | 0 |

Loose Equipment that the seat can pay to equip is rare on these tables:
voltron decks and Armed with Proof's Clues. So the games show no harm and
can't show a gain.

**Against the pin.** `boteval strength --seeds 4`: 14 of 24 (58.3%,
38.8–75.5), Elo +58 (−79 to +196), 0 stalls. The suite is 2794 of 2983 with
0 new misses, the same as develop. One unit test changed its position:
`TestTapOfferGuards/a_chump_that_kills_nothing` (`judged-ce8cc171-1023-s1`)
has two unattached +2/+0 Clues beside six lands, which now make that seat's
crack-back need even a 0/1 chump. The test takes the Clues' grant off so it
still pins only the chump.

**Kept** because it replaces a wrong reading of the board with what the seat
can see, and nothing regresses.
