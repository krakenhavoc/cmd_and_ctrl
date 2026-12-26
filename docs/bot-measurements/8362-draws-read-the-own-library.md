# Draws read the own library (#8362, S75)

`Config.DrawsReadOwnLibrary` (`own_library.go`; off =
`heuristic-without:DrawsReadOwnLibrary`), [ADR 0247](../decisions/0247-draw-aware-evaluation.md).
It's on in `DefaultConfig` and off in `BaselineConfig`. The field is in
`config_lands.go`, after `PriceRevealedLands`.

**What changes.** The runner tells each bot seat its own decklist once
(`aiseat.OwnDeckReader`, `own_deck.go`). The heuristic takes its own cards
in sight away from that list each decision and scales the rest to the
library's count. Five base rates read the result instead of a constant:

| where | constant | under the switch |
|---|---|---|
| `revealed_lands.go` `libraryLandEstimate` (reveal for lands, `revealFindsLand`) | 0.36 of the deck, less the lands in sight | the lands left in the own library |
| `draw_for_land.go` (a draw spell before the cast it may pay for) | 1 − 0.64ⁿ | hypergeometric on the own library |
| `dredge.go` (`millValue`, `dredgedLandsValue`) | 0.40 | the own library's land share |
| `landfall.go` `expectedLandfalls` | 0.40 a draw | the own library's land share |
| `unused_rows.go` (free cast off the top) | 0.40 at three mana, 0.60 uncapped | the own library's nonland share at that mana value, or of any |

Nothing about another seat is read (ADR 0247 §3). The fairness tests are
in `aiseat/own_deck_test.go` and `heuristic/own_library_internal_test.go`.

**Head to head, 576 games.** `boteval strength --current
heuristic-with:DrawsReadOwnLibrary --baseline heuristic --seeds 96
--no-suite` on develop `f517d34bb` (roll-up 102) plus this change: the
three curated tables, seeds 1000–1095, each deal in both seatings,
lockstep, rotation, turn budget 60, 4 games at a time, the flattened
`work/s82-cards` dump (35 `reversible_card` printings).

| run | games | switch on wins | share (95% CI) | Elo | pairs: same policy won both / split / with a draw | stalls |
|---|---:|---:|---|---|---|---:|
| on vs off | 576 (574 decided) | 287 | 50.0% (45.9–54.1) | +0 (−28 to +28) | 2 (on 1, off 1) / 285 / 1 | 2 |

Each table came out 96–96, or 95–95 with the two stalls. By deck the
largest gap was one game: simic-ramp 35 vs 34, mono-black-aristocrats 13
vs 14. Mean turns of a win were 10.9 on both sides. Three deals of 288
had a different result than seating alone would give, and five ended on
different turns in their two seatings. The switch seldom changes a move:
its consumers are land and spell odds that come up a few times a game.

**The two stalls** are one deal, seed 1029 on the
red/simic/esper/black table, in both seatings. With the switch off in
every chair that game ends on turn 9. With it on in two chairs the game
goes long, and turns 17–19 take minutes of engine time, though no
decision took more than 378 ms and none fell back. With a 9-minute wall,
the arena replay ends on turn 19 after 6m11s, with simic-ramp the
winner. That's a slow big board, not a loop. It's filed as #8398.

**Against the pin.** `boteval strength --seeds 4` (24 games) against
`heuristic-pinned` at `7f9090ce8b6f`. Develop `f517d34bb` and this branch
with the switch on are identical game by game: 15 of 24 (62.5%,
42.7–78.8%), Elo +89 (−51 to +229), pairs 5 (4/1) and 7 split, 0 stalls.

**Suite.** 2688 / 2893 on both (pin 890). The suite's positions are views
with no decklist told, so the switch has nothing to read there.

**Kept** because it doesn't regress (an interval of ±28 Elo around 0 over
574 decided games) and it replaces five guesses about the bot's own deck
with what a player at the seat knows. The games can't show its value
where it matters most: a deck whose land count is far from 36 in 99, or a
late game after most lands are drawn. Neither is common on the curated
tables. The owner's other examples (holding a counter for gas, outs to a
wipe) need consumers of their own.
