# A creature only this turn attacks (#8702, judged107)

Branch `feat/bot-r11-judged107-1`, on develop `03835e445` (roll-up 130).
Switch: `Config.TurnCreaturesAttack` (`turn_creature_attack.go`).

## Where it came from

The judged107 round played 18 all-heuristic four-seat precon games on
develop `03835e445`, judging mid-game attacks, blocks and removal targets.
Settings were `--rotate --lockstep --block-grace 0 --decision-log
--decision-log-mode all --oracle-text` and `GOMAXPROCS=1`, with decks from
the flattened `work/s82-cards` dump. Seeds were 10700000 + 100·*t* + *g*,
*g* = 0–5.

| table | decks |
|---|---|
| T1 | blc-animated-army, dsc-death-toll, lcc-veloci-ramp-tor, otc-most-wanted |
| T2 | mkc-deadly-disguise, m3c-eldrazi-incursion, otc-quick-draw, blc-family-matters |
| T3 | blc-peace-offering, mkc-revenant-recon, dsc-jump-scare, m3c-graveyard-overdrive |

A scan of every declare-attackers step found four windows where a creature
that is one only this turn (`creature_this_turn_only`) was offered an attack
and stayed home. A fifth, Cactus Preserve (a creature land with a mana
ability), is left out on purpose.

| seed, round, seat | what stayed home |
|---|---|
| 10700100 r5 s0 | Bello's Ghirapur Orrery, a 4/4 indestructible haste. No attack at all |
| 10700302 r12 s1 | Filigree Racer, crewed "to attack (+1.20)". Only Disa attacked |
| 10700305 r9 s0 | Filigree Racer, crewed "to attack (+1.20)". Three others attacked |
| 10700305 r8 s2 | Foreboding Steamboat (5/7), beside two attacking Clues |

## Measured

| measurement | result |
|---|---|
| `TestCrewedVehicleAttacks8702` | a crewed 3/3 at 4 life attacks the seat whose 1/5 can't kill it, not the one with the 4/4. With the switch off, the bot passes |
| `TestIndestructibleTurnCreatureAttacks8702` | an indestructible one attacks into a 4/4 |
| `TestTurnCreatureStaysHome8702` | it passes when every seat can kill it, when its {T} makes mana, and when it is a creature for good |
| T1 and T3 again with the fix, decision log on (12 games) | no creature that is one only this turn stays home with an attack on offer. The fallback fired 9 times: Orrery, Racer, Steamboat, and a Clue animated as a 6/6. Winners are unchanged. 10700302 and 10700305 end a round sooner |
| head to head on T1 and T3: two seats with the switch, two with `heuristic-without:TurnCreaturesAttack`, rotated, every deal in both seatings (seeds 10710100–111 and 10710300–311, no decision log) | the switch won **25 of 48** (52.1%, Wilson 38.3–65.5%). T1 13/24, T3 12/24. Of the 24 deals, the switch won 1 in both seatings, the old policy won 0, and 23 split |
| `boteval strength --seeds 4` against the pin (`7f9090ce8b6f`) | game for game the same as develop: 14 of 24, Elo +58 (−79 to +196) |
| strength suite | 2760 of 2956 both ways, 0 new misses |

The fallback seldom decides a game. It removes a decision that is clearly
wrong: paying for a crew "to attack" and then not attacking. It shows no
regression in games or in the suite.
