# A drain by devotion (#6724, S75)

In A 5008 sw of [the lost games](3615-learning-from-lost-games.md)
the last opponent was on 3 and the bot held Gray Merchant of Asphodel
beside Vindictive Vampire: a drain of 4. It recast Syr Konrad and lost.
The drain was declared nowhere, so the kill search counted nothing.
Gray Merchant now declares `DevotionDrain` and
`Config.DevotionDrains` counts it (bot.md [A drain by devotion](../bot.md#a-drain-by-devotion-6724-s75)).
The judged position's view was frozen without the declaration, so it was
dropped (owner decision 2026-12-22); `devotion-drain-93bbde3d-1553-s3` is
the same board with today's view of the card, and passes (the pin misses it).
`devotion_drain_test.go` pins the kill, and no kill with Gary's own two
pips at a seat on 3.

Measured on develop `98c3df32e` plus the change, 2026-12-17 UTC, curated
tables, decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened, lockstep, rotation, Wilson 95%
intervals, no stalls:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head against `heuristic-nodevotiondrains` | 1000–1023 | 144 | 72 / 72, 50.0% (41.9–58.1), Elo +0 (−56 to +56) | 0 / 0, 72 split |
| against the pin | 1000–1011 | 72 | 42 / 30, 58.3% (46.8–69.0), Elo +58 (−22 to +139) | 8 current, 2 pinned, 26 split |
| strength suite | | 845 positions | 680 (develop `5c2266282` 679 of 844; only the new position changes), the pin 416 | |

The head to head is a mirror: Gray Merchant is in two of table A's
decks, and no game turned on its drain. The change is kept for the
blind-confirmed decision it fixes, with no regression.

A second slice was tried and dropped: going to combat before any
further cast once the attack on board already kills a seat (A 5022 sw,
Craterhoof then three value spells). It missed six judged positions and
one gated one that today's heuristic passes, where the precombat cast
adds to the turn (Olivia's Wrath clearing blockers, Malakir Bloodwitch's
drain, a sacrifice outlet's kill), and the window itself was unclear
blind.
