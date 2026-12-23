# The commander in the two-turn rock comparison (#6655, S75)

`Config.PlanCommanderEngine` ([bot.md](../bot.md), the turn plan's table).
Round 7's judged turn 2–3 windows (#6655) had two misses with one cause:
the two-turn comparison (`rocknow.go`) priced the commander like any
other card, so the order that cast more cheap cards inside the horizon
won.

- `judged-f3bcd77c-332-s1`: Izzet Signet → Firebrand Archer now, then
  Veyran (+6.37), beat Veyran on curve now (+6.16).
- `judged-fb7a692f-166-s3`: Selfless Spirit now, then Arcane Signet →
  Zulaport Cutthroat (+4.56), beat Arcane Signet now, then Teysa on turn
  3 (+4.34).

The commander's price now counts again at half its value in whichever
turn a line casts it, so the turn-of-play discount takes a larger slice
off the order that lands it later. Now Veyran now wins (+8.12 to +7.84),
and so does the Signet then Teysa (+6.11 to +4.56). Both positions pass.
The credit is added after both turns' set searches and the bar, so no
turn's choice of cards changes, only which order wins.

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, `boteval strength`, two seatings, rotated, lockstep,
turn budget 60, 2026-12-18 UTC, develop `c5fa6470f` plus the change:

| run | seeds | games | current / other | share (95% CI) | Elo (95% CI) | deals won both ways (current / other / split) |
|---|---|---:|---|---|---|---|
| against `heuristic-nocommanderengine`, tables A–D | 1000–1015 | 107 | 52 / 55 | 48.6% (39.3–58.0) | −10 (−75 to +56) | 2 / 3 / 48 |
| this change against the pin, curated | 1000–1007 | 48 | 32 / 16 | 66.7% (52.5–78.3) | +120 (+18 to +223) | 8 / 0 / 16 |
| develop against the pin, same deals | 1000–1007 | 48 | 32 / 16 | 66.7% (52.5–78.3) | +120 (+18 to +223) | 8 / 0 / 16 |

The head-to-head run stopped at the session's 30-minute limit after
table D's eleventh game. Tables A–C are complete, and the four games
it was cutting short are left out. It is noise: five deals of 53
turned on the policy. Against the pin it scores exactly what develop
does on the same deals. The change is kept for the two decisions it
fixes, with no regression. The strength suite passes 848 of 1014,
against develop's 846, and no position is lost.
