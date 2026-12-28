# An extra turn that loses the game (#9676, S75)

`Config.DeclineExtraTurnLoss` ([the page](../bot/9676-an-extra-turn-that-loses-the-game.md),
`extra_turn_loss.go`) refuses a cast of Chance for Glory, Final Fortune, Last
Chance or Warrior's Oath. Each declares `Purpose.LosesAtExtraTurnEnd`. The switch lets the cast through
only when the bot's creatures' total power covers its open opponents' total
life. `heuristic-without:DeclineExtraTurnLoss` is the switch off.

**The audit table.** No arena table holds one of these cards. The audit and
the head to head used the otc precon table, with 15 monarch, initiative and
extra-turn cards swapped into the first mainboard slots of each deck, in a
local file that is not committed. Two Chance for Glorys are in it, one in
otc-most-wanted and one in otc-desert-bloom. In 16 all-heuristic games on
develop `8a659e1f4` (seeds 274000–274015), Chance for Glory was cast 7 times,
at 7 to 47 life, and its caster lost every one of those games.

**Unit tests.** `extra_turn_loss_test.go`. With a Murder on the stack aimed at
the bot's Titan and three opponents at 40, Chance for Glory is declined. With
the switch off it is cast as the shield, and so is a row that doesn't declare
the loss. At 10 power against three opponents at 3, the cast is priced as with
the switch off. At 7 power it is declined.

**Games.** Develop `8a659e1f4` plus the change, 2026-12-28 UTC. Decks come from
the `work/s82-cards` dump. Lockstep, rotation, turn budget 60, Wilson 95%
intervals, no stalls.

| run | tables, seeds | games | result | paired |
|---|---|---:|---|---|
| head to head against `heuristic-without:DeclineExtraTurnLoss`, both seatings | the audit table, 274100–274123, played twice | 48 | 32 / 16, 66.7% (52.5–78.3), Elo +120 | 11 / 3, 10 split |
| against the pin | curated, seeds 1000–1001 | 12 | 6 / 6, 50.0% (25.4–74.6), Elo +0 | 1 / 1, 4 split |

The rotation turns decks with their chairs. One run (heuristic chairs 0 and 2)
gives each policy only two decks, so the head to head is two runs on the same
24 deals, the second with the decks swapped between the policies' chairs. In
the first run the change won 20 of 24, and in the second 12 of 24. With the
switch off, Chance for Glory was cast 7 times. With it on, it was cast 3 times.
The one cast with a decision log was the extra turn the switch leaves open:
288 power against one opponent at 29, and that seat won the game. The curated
tables hold none of these cards, and develop plays the same 12 strength games
with the same winners. Suite: 2787 of 2975 on both, 0 new misses (judged 2377
of 2565). The games ran with `--no-tally`. The switch is kept because it
removes a decision that throws the game away, and the games and the suite show
no regression.
