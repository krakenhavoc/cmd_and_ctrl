# A held X draw and the development beside it (#6770, S75)

`Config.EndStepDrawLadder` (`eot_draws.go`). The enumerator offers an X
spell at its largest X only, and the turn plan keeps one candidate per
card, so a draw instant held for the end step before the bot's turn
(#6593) entered the plan at that X. On twenty lands Pull from Tomorrow
for 18 alone outscored a 5/5 for five, and the main phase held the draw
and cast nothing, where the 5/5 and Pull from Tomorrow for 13 together
are worth more. With the switch on, before the main phase passes to hold
the draw, it prices the draw at its offered X and at seven smaller ones
(each as the move it would be), each held as a reserve beside the best
set of this turn's other casts that leaves it open (`holdSet`, as
`HoldUpMana` weighs a hold). When the best of those beats the draw alone
by `PassThreshold`, the bot casts that set's first card; the draw stays
held, and the next window offers it at the X the rest of the mana pays.
The arena seats the switch off as `heuristic-nodrawladder`.

The window is rare: in 12 all-heuristic decision-logged games on tables
with simic-ramp, esper-control, azorius-counters and izzet-spellslinger
(seeds 56000–56005, 56100–56105) the main phase held a draw 14 times, and
none of them had a development worth casting beside it.

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, lockstep, rotation, Wilson 95% intervals, no stalls,
develop `d433e3758` plus this change:

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-nodrawladder`, curated table 1 and M4 (the Pull from Tomorrow decks) | 54000–54011 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0 | none: 24 split |
| `boteval strength` against the pin, mixed tables M1–M8 | 52000–52003 | 64 | 40 / 24, 62.5% (50.3–73.3), Elo +89 (+2 to +176), the same games as develop | 12 current, 4 pinned, 16 split |
| strength suite | | 1013 positions | 845, as develop (no new miss), the pin 448 | |

Both are exact mirrors: no game changed. It is kept for the clearly wrong
decision it removes (`TestHeldXDrawLeavesRoomForDevelopment`).
