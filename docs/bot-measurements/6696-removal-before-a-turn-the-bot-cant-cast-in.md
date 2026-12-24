# Removal before a turn the bot can't cast in (#6696, S75)

`Config.ActBeforeLockedTurn` (`locked_turn.go`; off =
`heuristic-without:ActBeforeLockedTurn`): instant removal is not held for an
opponent's turn when that opponent stops the bot casting in it and the
creature it removes is what makes that turn's swing lethal. In
`judged-ef05687d-1492-s1` (judged38) the bot was at 15 life with Swords to
Plowshares and a Plains up, facing Korvold 9/9, Dragonlord Dromoka 6/8 and
a 4/5, all flying. It held Swords through every window it had and died to
the swing. The position passes and leaves `known-misses.txt`.

The lock is new on the wire: `ability_rows[i].locks_opponents_on_your_turn`,
taken from the restriction `effects.OpponentsCantCastDuringYourTurn`
declares. The position's frozen view gains it on Dromoka's row, as a live
view sends, and nothing else in it changes. The other frozen views that hold
one of these cards were not changed in the tree.

`locked_turn_test.go` holds three windows (both main phases and the end step
of the player before the locked turn) and four guards: no lock, a swing that
does not kill, one that kills without the pick too, and one the bot's
blockers stop. `aiseat/locked_turn_bot_test.go` plays the real Dromoka and
Swords through the engine's view and enumerator, at 12 life and at 40.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-without:ActBeforeLockedTurn` on the curated table with the Dromoka deck (mono-green-stompy, mono-white-weenie, boros-voltron, wubrg-dragons) and the wide table with selesnya-tokens (selesnya-tokens, azorius-counters, golgari-reanimator, mardu-vampires), both seatings, rotated, lockstep | 7696000–7696007 | 32 | 16 / 32, 50.0% (33.6–66.4), Elo +0; pairs 0 / 0 / 16 split (an exact mirror) |
| `boteval strength --seeds 4` against the pin, develop `3fbdfe47d` then the branch | 7600000–7600003 | 24 | 17 / 24 on both, 70.8% (50.8–85.1), Elo +154; all 24 games the same winner on the same turn |

The suite is 2050 of 2502 against develop's 2049 (pin 750); no other
position changes, nor did any with the new row field added to the other
frozen views that hold such a card as well (49 of the 52 took it). The
games cannot tell the rule from noise: it needs a lock, a swing that kills
and removal in hand at once. It is kept because it removes a clearly wrong
decision with no regression in the games or the suite.
