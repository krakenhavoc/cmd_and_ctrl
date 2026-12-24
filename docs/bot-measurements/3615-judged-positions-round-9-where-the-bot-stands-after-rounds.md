# Judged positions, round 9: where the bot stands after rounds 6–8 (#3615, S75)

The judged-positions method (above) repeated on develop `800e46342`, after
rounds 6–8, over **all** decision kinds rather than one area. 48
all-heuristic four-seat games, 12 on each curated table and 12 on wide
table D (seeds 12000–12011, 12100–12111, 12200–12211, 12300–12311,
`--rotate --lockstep --block-grace 0`, turn budget 60, no stalls), with
decks dealt from the `work/s82-cards` dump (its 35 `reversible_card`
printings flattened). A script classified every window with two or more
distinct non-mana moves into eleven kinds, skipped Layer A's forced
windows, and sampled 32 of each, at most one per game per kind where it
could: mulligan, land (two or more different land drops), cast (own main
phase, empty stack), tapping (a `{T}` or crew activation, a shock land's
life payment), trigger order, attack (the first declaration of a step),
block, target (a target prompt), pass/hold (an instant, flash or
activation offered off the bot's own main phase or over a stack item),
politics (a choose-a-player prompt, or an attack with two or more seats
offered) and choice (searches, scry, discards, may-prompts). One trigger
window with 140 orders was dropped as unjudgeable.

Twelve blind passes judged the 351 sheets. A sheet is the `suite render`
board text for the seat's own deck, the plan line, commander damage by
commander, the oracle text of every card it names, and the moves without
mana taps or any marker. Every window either policy got wrong (65) was then
re-derived by a second reviewer with the chosen move shown: 45 kept, 13
dropped as arguable or move order, 7 with the chosen move added to the
accepted set. That left **248 judged** (48 trivial, 55 arguable). Both
policies were then asked the labelled windows with `boteval suite run`.

| area | judged | heuristic | heuristic-pinned |
|---|---:|---|---|
| mulligan | 28 | 25 (89%, 73–96) | 25 (89%, 73–96) |
| land | 27 | 24 (89%, 72–96) | 23 (85%, 68–94) |
| cast | 28 | 25 (89%, 73–96) | 24 (86%, 69–94) |
| tapping | 22 | 20 (91%, 72–97) | 19 (86%, 67–95) |
| trigger order | 0 (30 of 31 trivial) | — | — |
| attack | 21 | 21 (100%, 85–100) | 20 (95%, 77–99) |
| block | 19 | 15 (79%, 57–91) | 16 (84%, 62–94) |
| target | 26 | 17 (65%, 46–81) | 15 (58%, 39–74) |
| pass / hold | 24 | 18 (75%, 55–88) | 16 (67%, 47–82) |
| politics | 25 | 23 (92%, 75–98) | 21 (84%, 65–94) |
| choice | 28 | 26 (93%, 77–98) | 25 (89%, 73–96) |
| **all** | **248** | **214 (86%, 81–90)** | **204 (82%, 77–87)** |

Every trigger-order window but one was trivial: the bot's simultaneous
triggers rarely interact on these decks, so the area has no measurement.
Three areas are under 80% or below the pin, each filed with its windows:
targeting (#6699: a destroy aimed at indestructible Purphoros four times,
graveyard returns that pick the weaker card), pass/hold (#6700: removal on
a 1/1, damage into protection, upkeep mana sinks that lose mana) and
blocking (#6701: no double block that kills a commander, a kill that sets
off the attacker's Grave Pact; the pin is one window ahead). Mulligans
are at 89%, but one of their three misses keeps a 0-land seven after a
mulligan (#6702). Most misses are shared with the pin: of today's 34, only
three are new since the pin, and the pin misses 13 that today's gets.

**In the suite.** 57 more `judged` positions, their second tag the kind
above and the third the judge's mistake class: the 34 disagreements, with
the bot's move as a reject and a line in `known-misses.txt` naming the
issue, the 13 windows only the pin misses, and one agreement per kind. The
suite is 623 positions; today's heuristic passes 541 and the pin 365.
