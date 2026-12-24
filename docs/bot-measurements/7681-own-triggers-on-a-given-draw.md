# The bot's own triggers on a card it hands an opponent (#7681, S75)

`Config.CreditOwnDrawTriggers` (`own_draw_triggers.go`; off =
`heuristic-without:CreditOwnDrawTriggers`). A card the bot gives an opponent
was only a loss, even with Consecrated Sphinx and Smothering Tithe on the
bot's side. `giftsValue` now adds what the bot's own `opponent_draw` rows
give it: their cards in the hand room left, and their tokens, half while that
opponent has open mana to pay the Tithe's {2}.

`TestLoranDrawsForTheSphinx` fails with the switch off;
`TestOwnDrawTriggerCredit` pins each amount.

`judged-ef3707ec-1685-s2`, the window this came from, stays a known miss.
Its frozen Sphinx row declares nothing, and declaring it is not enough: with
nine cards in hand the Sphinx's two count a quarter each, and passing still
wins. The same board with the Sphinx declared and four cards in hand draws
with Loran at +1.75, and passes with the switch off.

Head to head, both seatings, lockstep, rotation, turn budget 60, Wilson 95%
intervals:

| tables | seeds | games | result |
|---|---|---:|---|
| esper-control, orzhov-aristocrats, mono-white-weenie, boros-voltron | 7681000–7681005 | 12 | 6 / 6 |
| esper-control, dsc-miracle-worker, simic-ramp, orzhov-aristocrats | 7681000–7681005 | 12 | 6 / 6 |
| **both** | | 24 | **12 / 12, 50.0% (31.4–68.6), Elo +0; pairs 0 / 0 / 12 split** |

Strength suite: 2190 of 2639, with the same 449 known misses as before and no
new one. The games show no effect either way: every pair split,
and how often the credit changed a decision was not counted. It is kept
because it corrects the price with no regression.
