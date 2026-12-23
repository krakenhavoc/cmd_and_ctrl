# A Treasure for a mana rock (#7360, S75)

`Config.LeftoverTreasureBuysMana` (`leftover_treasure.go`) narrows
#7244's `LeftoverKeepsTreasures`: a cast that makes at least the mana its
Treasures pay every turn after (a rock or a dork by `repeatableMana`, a
spell by the lands its purpose puts onto the battlefield) is leftover
again, because the Treasure becomes a mana every turn. Off, as the
arena's `heuristic-treasurekeptfromramp`, the bot keeps the Treasure and
the rock stays in hand.

Found by #3615's data34 round: develop `e42b4ef5c` (roll-up 39) against
the pin on the six precon tables, seeds 840000–840047, replayed deal for
deal on roll-up 36 (`ff841eeed`). Three of roll-up 36's wins that went
to the pin begin at this pass, and each replays to roll-up 36's game
with `heuristic-leftovertreasures`: Arcane Signet (otc 840022 A, turn 7),
Perception Bobblehead (otc 840042 A, turn 8) and Rampant Growth (m3c
840033 B, turn 5). Their boards are the strength suite's
`leftover-ramp-89b9cd28-1040-s2`, `leftover-ramp-7a4a2dea-1391-s0` and
`leftover-ramp-8bbb50ce-757-s2`; `TestLeftoverTreasureBuysARampCast`
pins all three with the switch on and off. The Dig Site's
`judged-8537368e-2470-s1` still keeps its Treasures. Decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened,
lockstep, rotation, `BlockGrace` off, turn budget 60.

| run | seeds | games | result |
|---|---|---:|---|
| data34's five deals whose first difference is a rock or ramp kept beside a Treasure, branch | 840022 A, 840042 A, 840033 B (m3c), 840034 B, 840028 B (m3c) | 5 | each replays to roll-up 36's game: three back to today's bot, two (Talisman of Creativity, Commander's Sphere) back to the pin |
| head to head against `heuristic-treasurekeptfromramp`, `--tables precon` | 850000–850015 | 192 | 95 / 97, 49.5% (42.5–56.5), Elo −4; deal pairs 0 / 1 / 95 split |
| `boteval strength --seeds 8` against the pin, develop and branch | 1000–1007 | 48 | 29 / 48 on both, 60.4% (46.3–73.0), Elo +73; pairs 6 / 1 / 17; 48 winners the same, 47 on the same turn |

The one head-to-head deal won both ways (dsc 850008) is the switch: in
seating A the Commander's Sphere is cast at turn 7 and dsc-miracle-worker
wins at turn 10; seating B never meets the window. The games cannot tell
the switch from noise (three deals each way). It is kept because the
pass it removes is a clearly wrong decision. Suite: 1406 of 1646 against
develop's 1403 of 1643 (pin 571), no new miss.
