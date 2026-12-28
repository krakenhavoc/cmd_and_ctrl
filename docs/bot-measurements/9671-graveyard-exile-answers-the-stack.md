# A single-card graveyard exile answers the reanimation on the stack (#9671, S75)

`Config.ExileAnswersStackPick` (`heuristic/graveyard_exile_stack.go`). It came
out of look17's audit of the look-ahead on graveyard-hate timing (#8362, ADR 0247
§3). **It ships on.**

## The miss

A whole-graveyard exile already counted what it answers on the stack
(`stackAimsAtGraveyard`, #8219). A single-card exile didn't: Scavenging Ooze,
Lion Sash and Cling to Dust all go through `graveyardExileValue`, which priced
every opposing nonland card at a flat `FuelIdle`. On `sinkBoard`, seat 1's
Animate Dead is on the stack, aimed at a 2/2 creature card that sits beside a
6/6. Lion Sash with {W} open priced the two picks the same (+1.60), exiled the
6/6, and let the reanimation resolve. That happened in seat 1's upkeep, main
phase and end step.

With the switch on, the card a stack item aims at is worth `stackGraveyardPick`
plus its mana value more: the same per-card value that the whole-graveyard
exile adds, read through one helper (`stackAimsAtCard`). `stackAimsAtGraveyard`
now sums that helper, and it skips a teammate's stack item as well as the bot's
own.

`TestGraveyardExileAnswersTheReanimationTarget`: with the switch, the bot exiles
the target in all three steps. Backed out, it reproduces the miss. With an empty
stack, both picks keep their old prices.

## Measurement

The head to head is `heuristic` against
`heuristic-without:ExileAnswersStackPick`. It uses the two lineups where
mono-green-stompy's Scavenging Ooze meets golgari-reanimator:
`golgari-reanimator, mono-green-stompy, orzhov-aristocrats, izzet-spellslinger`
(the bot222 table) and
`selesnya-tokens, mono-green-stompy, golgari-reanimator, mardu-vampires`. The
seeds are 1000–1031, with both seatings of each deal.

| games | on | off | share | 95% CI | Elo | same policy won both seatings (on / off) | split |
|---:|---:|---:|---:|---|---:|---|---:|
| 128 | 64 | 64 | 50.0% | 41.5–58.5 | +0 (−60 to +60) | 0 / 0 | 64 |

No deal changed: the window (an opposing reanimation aimed into a graveyard
while the bot holds a single-card exile with mana open) is rare on these tables.
Against the pin, `boteval strength --seeds 8` gives **31 of 48, 64.6%
(50.4–76.6), Elo +104**, which is develop's figure. The suite is 2787 of 2975
with the switch on and off, with 0 new misses (`judged` 2377 of 2565).

It is kept on because it removes a clearly wrong decision and regresses nothing.
