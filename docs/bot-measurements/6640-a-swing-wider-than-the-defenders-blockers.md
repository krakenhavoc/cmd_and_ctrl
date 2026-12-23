# A swing wider than the defender's blockers (#6640, S75)

Round 5's strength run had the aggressive decks no better than the pin
(mono-red-aggro 21 / 23 and mono-white-weenie 21 / 23 of 64; table A −11
Elo). #6640 looked for why in 48 four-seat games on develop `3b2996c94`
with decision logs (tables A and B, seeds 11000–11011 and 11100–11111,
each lineup played twice so each policy held each deck once): burn and
mana use were the same under both policies, and today's heuristic
attacked less with the aggressive decks (weenie declared 55% of the
bodies it was offered against the pin's 66%; stompy 65% against 69%).
One clear mistake inside that is fixed here: a swing of several
attackers into fewer blockers was never started
([bot.md](../bot.md#a-swing-wider-than-the-defenders-blockers-6640-s75)). Of
167 windows in those logs where the aggressive deck passed with an attack
on offer, the swing price sends one in 22.

The curated tables, seeds 1000–1031, two seatings, lockstep, 2026-12-16
UTC, decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, measured on develop `3b2996c94`:

| run | games | current / other | share (95% CI) | Elo (95% CI) | deals won both ways (current / other / split) |
|---|---:|---|---|---|---|
| head to head against `heuristic-nowide` | 192 | 96 / 96 | 50.0% (43.0–57.0) | +0 (−49 to +49) | 5 / 5 / 86 |
| develop against the pin | 192 | 112 / 80 | 58.3% (51.3–65.1) | +58 (+9 to +108) | 24 / 8 / 64 |
| this change against the pin | 192 | 109 / 83 | 56.8% (49.7–63.6) | +47 (−2 to +97) | 24 / 11 / 61 |

Against the pin the aggressive decks moved within noise (mono-red-aggro
10 / 10 to 11 / 9, mono-green-stompy 2 / 6 to 3 / 4, mono-white-weenie
12 / 13 both). The change does not beat noise and does not make the
aggressive decks measurably better; it is kept because it removes the
held-back swing with no regression. No strength-suite position changes
(323 of 355 on `3b2996c94`).
