# The library cards the bot knows (#8625, S75)

`Config.KnownLibraryCards` (`known_library.go`; off =
`heuristic-without:KnownLibraryCards`) is [ADR 0247](../decisions/0247-draw-aware-evaluation.md)
amendment 4, #8474 piece 4. It is on in `DefaultConfig` and off in
`BaselineConfig`. The field is in `config_lands.go`, after
`WipeOutsCountHand`, and it needs `DrawsReadOwnLibrary`.

**What changes.** The own-library model spread every card still in the library
evenly over it, so a land the bot had scryed to the bottom still counted
towards its next draw. The seat's view already shows the cards of its own
library it knows, by name and in place, until a shuffle. The model now reads
those where they lie and draws only the other positions from the rest of the
deck. Nothing is remembered between decisions.

Nothing about another seat is read. The tests are
`heuristic/known_library_internal_test.go` and, on a real scry and shuffle,
`TestAScryLeavesTheSeatKnowingBothEnds` (`protocol`).

**How often it matters: seldom.** Over 6 curated games (seed 1000) the bot
knew a library card at 2,815 decisions, and in 397 of them it knew the top
one. The prices asked about the next cards 3,744 times, all but one of them
for outs to a wipe. Over 6 more games (seed 2000) that answer moved in 552 of
5,341 asks, and never by more than 0.007 of the reserve.

**Head to head.** `boteval strength --baseline
heuristic-without:KnownLibraryCards --no-suite`, on develop `3c55b1051`
(roll-up 126) plus this change: lockstep, rotation, turn budget 60, each deal
in both seatings, a card dump holding only the arena decks' cards.

| tables | games | switch on wins | share (95% CI) | Elo | deals that differed | stalls |
|---|---:|---:|---|---|---:|---:|
| curated, seeds 1000–1047 | 288 | 144 | 50.0% (44.3–55.7) | +0 (−40 to +40) | 2 of 144 | 0 |
| precon, seeds 1000–1023 | 288 | 144 | 50.0% (44.3–55.7) | +0 (−40 to +40) | 0 of 144 | 0 |

A deal differs when its two seatings end on different turns or with another
chair winning. Only two did, so the games say the change does no harm there
and nothing about whether it helps.

**Against the pin.** `boteval strength --seeds 4`: 14 of 24 (58.3%,
38.8–75.5), Elo +58 (−79 to +196), 0 stalls. Suite 2756 of 2952, 0 new
misses (the pin 908). The suite's positions carry no decklist, so the switch
has nothing to read there.

**Kept** because it replaces a wrong reading with what the seat knows and
regresses nothing. A price that would use it more is not here: whether to
shuffle away, or draw, a top card the bot knows.
