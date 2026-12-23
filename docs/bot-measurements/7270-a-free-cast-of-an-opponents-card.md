# A free cast of an opponent's card (#7270, S75)

data29's games (see #7269) showed a second decision that was clearly
wrong. Silent-Blade Oni and Extract Brain offer a free cast of a card in an
opponent's hand. `castSource` found a cast's card only in the bot's own
zones, so the cast was priced as an unknown card, a flat −1.20 under the
decline's 0, and the bot never cast one. Eternal Witness, Polygoyf and
Drowner of Hope were declined off Extract Brain (395105 A, turn 6), and
Bloodline Necromancer off the Oni (395100 A, turn 11). The pin has the
same code, and four windows came up in 128 games, all on otc-grand-larceny.
`Config.CastSeesOpponentCards` (`opponent_cards.go`) finds the card in an
opponent's hand or library when the view shows it, as a copy the bot
controls, and prices the cast as that card. The four recorded windows
replay to Drowner of Hope (+6.22), Bloodline Necromancer (+3.75; Wakening
Sun's Avatar, whose sweep takes the bot's own board, is −7.08) and
Propaganda (+0.80). `heuristic-blindtheircards` seats the switch off.

Measured on develop `4c0cc390d` plus this change, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened,
lockstep, rotation, `BlockGrace` off, turn budget 60, Wilson 95% intervals:

| run | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-blindtheircards`, four precon tables each with otc-grand-larceny, both seatings | 397100–397407 | 64 | 31 / 33, 48.4% (36.6–60.4), Elo −11; pairs 0 / 1 / 31 split |
| `boteval strength --seeds 8`, against the pin | 1000–1007 | 48 | 31 / 17, 64.6% (50.4–76.6), Elo +104; pairs 8 / 1 / 15 |
| the same, on develop | 1000–1007 | 48 | 31 / 17; all 48 games the same winner on the same turn |

Strength suite: 1297 of 1514 on both, the pin 538, no new miss. The games
can't tell the two apart; the change is kept for the decision it fixes.
