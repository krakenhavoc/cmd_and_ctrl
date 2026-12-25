# #8102: the free planar die before a hold

`Config.RollDieBeforeHold` (`planar_die_hold.go`; off is
`heuristic-without:RollDieBeforeHold`). Four hold rewrites turn the bot's own
main phase into a pass to keep mana up for an instant or a flash card
(`holdPassReasons`). Before this, the `{0}` planar die (CR 901.9) lost to
that pass, though the roll spends none of the held mana. The switch rolls the
free die first, as `FreeBeforeHold` (#7060) does for a free loyalty ability.
The next window makes the hold again. A die priced above `{0}` is still never
taken (#6519).

**The windows.** data85 played 24 all-heuristic four-seat Planechase games:
tables `m3c-tricky-terrain, otc-quick-draw, lcc-ahoy-mateys, dsc-jump-scare`
(8085100–107), `blc-squirreled-away, mkc-revenant-recon, dsc-miracle-worker,
lcc-veloci-ramp-tor` (8085200–207) and `m3c-graveyard-overdrive,
mkc-deep-clue-sea, blc-family-matters, dsc-endless-punishment`
(8085300–307). The bot didn't roll on 20 of its 971 turns that reached a
main phase. On 19 of those turns, the last window with the die on offer
ended on a hold pass (the table is on #8102). The 20th is past the
decision log's size cap.

All runs: `boteval arena --planechase` (new here: the table's Planechase
option on, with the dump's planes as the communal planar deck, as the live
server does), `--oracle-text`, lockstep, rotation, `--block-grace 0`, turn
budget 40, `GOMAXPROCS=1`, and the `work/s82-cards` dump with its 35
`reversible_card` printings flattened.

| measure | develop | branch |
|---|---|---|
| data85's 24 games, same seeds and tables: own turns with a main phase on which the bot never rolled | 20 of 971 (2.1%) | 1 of 951: 8085304 turn 28, where the seat died in its precombat main to Black Market Connections' forced mode, before it had priority |
| the same games: rolls taken, rolls paid for | 969, 0 | 966, 0 |
| the same games: stalls, draws | 0, 0 | 0, 0 |
| head to head, on vs off, two seats each, both seatings, rotation, Planechase on: `m3c-graveyard-overdrive, mkc-deep-clue-sea, blc-family-matters, dsc-endless-punishment` (8102300–307) and `m3c-tricky-terrain, otc-quick-draw, lcc-ahoy-mateys, dsc-jump-scare` (8102100–107) | — | 18 / 32 to the switch on, 56.3% (39.3–71.8%); pairs won by the same policy in both seatings: 2 (on 2, off 0), split 14; 0 stalls |
| `boteval strength --seeds 4` against the pin (no Planechase, so the switch never fires), develop `99ec60b66` | 16 / 24 (66.7%, 46.7–82.0%), Elo +120, pairs 5 / 1 / 6 split | the same, game for game |
| strength suite | 2593 / 2810 (pin 847) | 2593 / 2810 |
| the same two rows on develop `8c583e70d` (roll-up 81, the branch's base) | 16 / 24, Elo +120; suite 2602 / 2820 (pin 852) | the same, game for game; suite 2602 / 2820 |

The games are not identical between the two runs, because a seeded
Planechase game does not replay exactly (#8097). So the first rows compare
rates over the same seeds, not game for game. The head to head is noise: a
free roll a turn is a small edge. The switch is kept because it removes a
clearly wrong decision, throwing away the turn's free roll, and nothing
regressed.
