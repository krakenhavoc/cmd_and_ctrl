# A sweep whose X is paid in life (#6711, S75)

Toxic Deluge's X was free, and the enumerator offers only the largest X.
In #3615's lost-games pass (see [Learning from lost
games](3615-learning-from-lost-games.md)) that was the decisive
decision of five games, and the blind judge confirmed all five. The bot
paid 20 life (of 34, 39 and 29) where X = 5 to 8 killed the same board,
18 of 19 where a 3-power attack was lethal, and 7 of 8 into an opponent's
Cauldron of Essence. `Config.PriceXLifeSweeps` (bot.md [A sweep whose X is
paid in life](../bot.md#a-sweep-whose-x-is-paid-in-life-6711-s75)) charges
the life and refuses a cast below `LifeFloor`. The Cauldron window
(`judged-f7c3a541-1604-s1`) now passes. The X = 20 window at 34 life
(`judged-cb617918-1012-s2`) stays a known miss: 20 life at 34 costs 2.4,
and Deluge plus Solemn Simulacrum still outscores Austere Command alone.
That case needs the smaller X, which #6711 leaves open. The suite goes
from 518 of 566 to 519 of 568.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-freexlife`, tables A–E | 1000–1015 | 160 | 79 / 80 (1 draw), 49.7% (42.0–57.4), Elo −2 (−56 to +52) | 1 / 1, 77 split |
| `boteval strength` against the pin, wide tables D–E (the decks with Toxic Deluge), develop `800e46342` | 1000–1015 | 64 | 30 / 32 (2 draws), 48.4% (36.4–60.6), Elo −11 | 6 / 7 |
| the same with this change | 1000–1015 | 64 | 31 / 31 (2 draws), 50.0% (37.9–62.1), Elo +0 | 6 / 6 |

The curated decks hold no Toxic Deluge, so their games do not change. In
games it is noise. It is kept for the suicidal Deluge it refuses.
