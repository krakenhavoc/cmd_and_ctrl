# A binned card that returns itself (#7331, S75)

Follows [what a binned card is worth](7331-what-a-binned-card-is-worth.md),
which credits a free return by another card. This one is the card's own paid
return: a nonland card that returns itself from the graveyard, for mana and
life the bot will have, keeps `FuelRecast` (0.55) of its worth as the next draw
when a surveil puts it there (`BinnedCardReturnsItself`,
[bot.md](../bot.md#pending-choice-answers-3615-s75)). The share is the one a
discard already gives such a card (`DiscardSeesReturn`); no number is new.

| window | off | on |
|---|---|---|
| `judged-79629853-941-s0` | Surveil 2: keep all on top | Surveil 2: Reassembling Skeleton to graveyard |

The server didn't send a surveil's options their `ability_rows`, so the bot
could not see the return; now it does. The position was captured before that,
and its Skeleton now carries the row the server sends today. Nothing else in
it changed.

On the strength suite 2486 of 2752 positions pass, against 2485 with the
switch off, and no other position's pick changes. A second check gave every
option of the suite's 14 surveil positions the rows a live view carries, with
the same result.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-without:BinnedCardReturnsItself`; two mkc-revenant-recon, mkc-deep-clue-sea, simic-ramp; both seatings, lockstep | 7333000–7333007 | 16 | 8 / 16, 50.0% (28.0–72.0); pairs 0 / 0 / 8 split |

**The games never reached the rule.** mkc-revenant-recon holds Reassembling
Skeleton, but none of the 178 surveils in the decision logs showed it, so the
switch changed no answer. (One game in each seating hit the log's size cap, and
its last surveils aren't counted.) The match shows only that nothing broke; the
switch is on for the suite position and the unit tests.
