# The lands the next spell needs (#7634, S75)

`Config.UntapForHand` (`untap_for_hand.go`): an "untap up to N lands" untaps
the lands whose colours the hand needs, and the turn plan counts on that pick.

Why #6767's `PlanLandRefunds` did not cover the board of
`judged-ccf70abc-2151-s2`. Two causes, one on top of the other:

- The frozen view predates `refunds_lands`, so the plan sees no refund.
- With the refund declared on a copy, the bot still cast Struggle for Project
  Purity ({3}{U}) alone. Four lands were open and nine tapped. The untap pick
  took any three of the bot's lands alike, so the plan assumed the worst three
  of twelve and counted no {U}. The enumerator's cap of 12 also offered only
  sets of three built on the first two lands.

Now the bot names the lands, `legal.Options.OrderUntap` puts them first in the
pool, and the plan uses the same pick. The switch is off in the baseline.
`heuristic-without:UntapForHand` seats it off. Tests:
`untap_for_hand_test.go`, `untap_for_hand_internal_test.go`,
`legal/untap_order_test.go` and `suite/issue7634_frantic_search_test.go`,
which runs the judged board with `refunds_lands` declared on a copy.

Cauldron of Essence also declares its death drain, with fields that existed.
On a copy of `judged-9c0352b2-1793-s1`, Deadly Dispute sacrificing the Elephant
goes from -2.00 to -1.40, still below passing.

| run | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-without:UntapForHand`, `--tables wide` | 1000–1003 | 16 | 7 / 7 and 2 draws, 50.0% (26.8–73.2), Elo +0; deal pairs 0 / 0 / 7 split, 1 drawn |
| the drawn deal alone (table 2, seed 1000) | 1000 | 2 | 1 / 1, both at turn 20 |
| the same deal, switch off in every seat | 1000 | 2 | 1 / 1, both at turn 20 |

The two draws are the 10-minute wall clock at turn 19, with four games sharing
one CPU. Alone, the deal takes over five minutes and ends.

No curated deck runs a card that untaps lands, so the curated tables would
compare the bot with itself. The wide tables have three such decks.

Suite: 2172 of 2637 (pin 787), 465 known misses, no new miss. No position
changes: the issue's three stay missed.

What the games cannot show: no deal was won by the same side in both
seatings, so they show no gain and no loss. 16 games would miss any but a very
large effect, and how often the switch changed a decision was not counted. The
Cauldron declaration has no switch and was in both seats, so it was not
measured.
