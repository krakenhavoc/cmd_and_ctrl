# Draw spells priced by their cards (#6593, S75)

Four draw spells declared no purpose, because their amount is not a
printed number, so the heuristic priced them by mana value: Pull from
Tomorrow for X=1 the same as for X=6, Shamanic Revelation with no
creatures as readily as with seven, Return of the Wildspeaker's draw
mode at 1.80 with a 6-power creature out. The catalog now declares what
each counts (`draws_is_x`: Pull from Tomorrow, Sphinx's Revelation;
`draws_counted`: Shamanic Revelation `creatures`, Return of the
Wildspeaker's draw mode `greatest_power_non_human`; `pile_split`: Fact or
Fiction 5), and `draw_value.go` turns that into cards on the bot's board
(Fact or Fiction's kept pile is (5−1)/2 = 2 cards). With
`Config.PriceDrawRoom`, a card past the hand the bot can keep through its
next cleanup (the cap, less the hand after the cast, plus one card played
first on its own turn or two on an opponent's) is a quarter of a card, so
Pull from Tomorrow for 17 into a hand of seven is no longer worth 10
cards. `heuristic-nodrawcount` seats today's heuristic with both off.

The strength suite's position `draw-count-b3df85e0-1306-s0` (gated) is
the window that showed it: postcombat, two cards in hand and three
creatures, develop cast Overrun (1.80, a pump for creatures that had
already attacked) over Shamanic Revelation (1.80, three cards); today it
draws three (2.40). The position's frozen view carries today's
`draws_counted`. No Fact or Fiction or Pull from Tomorrow position was
added: every window in the logs where the price decides it is a question
of when to cast an instant (#6596), not of what it draws.

Measured on develop `ad5fc7925`, dump from `work/s82-cards` with its
35 `reversible_card` printings flattened:

| run | seeds | games | result |
|---|---|---:|---|
| head to head: two `heuristic` chairs against two `heuristic-nodrawcount`, rotated, lockstep | 9100–9123, 9200–9223, 9300–9323 (one table each) | 72 | 34 of 72 decided, 47.2% (36.1–58.6) |
| `boteval strength --seeds 24`, this change against the pin | 1000–1023 | 144 | 73 of 144, 50.7% (42.6–58.7), Elo +5 |
| `boteval strength --seeds 24`, develop against the pin, same deals | 1000–1023 | 144 | 72 of 144, 50.0% (41.9–58.1), Elo +0 |

Intervals are Wilson 95% over decided games; no run stalled. Neither
difference is detectable, as expected of five cards in three decks. The
strength suite is 227 of 244 today (the pin 202): the new position is the
one gained.

In the head to head, games where each card was offered and cast:

| card | this change | `heuristic-nodrawcount` |
|---|---:|---:|
| Fact or Fiction | 4 of 12 | 2 of 3 |
| Pull from Tomorrow | 4 of 10 | 6 of 8 |
| Shamanic Revelation | 4 of 6 | 5 of 8 |
| Sphinx's Revelation | 3 of 7 | (not offered) |

The cast rates did not rise: what changed is which windows the spells
are cast in. Pull from Tomorrow for X=1 or 2 (priced 0.10 now, 0.60 to
1.20 before) and Shamanic Revelation with one creature no longer outbid
anything; Pull from Tomorrow for 6 with four cards in hand is 4.50 (3.60
before).

Fact or Fiction is still cast in few of the games it is offered in: at
two cards it is priced exactly as before, and in the logged windows it
lost to a land drop, a wipe, the commander or a bigger creature, plays
the count does not change. What would change it is casting it in an
opponent's end step with the mana held up, which is #6596.
