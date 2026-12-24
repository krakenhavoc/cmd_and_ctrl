# #7828: the upkeep's draw-punisher removal at the card's best pick

`Config.PunisherPickAtBest` (`punisher_pick.go`; off =
`heuristic-without:PunisherPickAtBest`). bot60, round 11.

## What changed

#6626's `removesDrawPunisher` lets removal cast in the bot's own upkeep at an
opposing permanent with an `opponent_draw` row, while every other pick of the
same card waits for the main phase (`WaitForMain`). The card went at the
punisher whatever it was worth. Now, when the window's decision is such a cast
and the same card has a pick priced more than `HeldPickMargin` above it plus the
life the draw step's trigger would cost (`LifeCostValue`), the decision casts
the card at that pick. A draw whose loss would kill the bot is still answered at
the punisher.

## Found in

bot60's held-removal release audit: 48 all-heuristic four-seat precon games on
develop `4cb74a090` (roll-up 65), lockstep, rotation, `--block-grace 0`,
decision log `all`, turn budget 40, `work/s82-cards` dump with its 35
`reversible_card` printings flattened. There were 5 upkeep casts at a draw
punisher. Two were at a far worse pick than the card's best:

| seed | turn | bot life | cast at (Rank) | best pick of the same card (Rank) |
|---|---|---|---|---|
| 600027 | T7 | 26 | Stroke of Midnight at Scrawling Crawler (3.83) | Avenger of Zendikar (19.56) |
| 600036 | T9 | 15 | Suspended Sentence at Fate Unraveler (5.57) | Bronzebeak Foragers (7.12) |

Replayed through `Decide`, those two windows now cast at the Avenger and the
Foragers. The other 2928 own-upkeep windows of the 48 games, including the three
punisher casts that were the best pick or a lethal draw, decide as before.

## A first cut that was dropped

It held the card for the main phase with its other picks. Head to head it was
30 / 64 and fired twice. In one of the two games the held Reality Shift was never
cast at all, which is #6767's finding that a held answer often never fires. So
the card is spent now, at its best pick, as `KeepBestPick` does.

## Head to head

Two seats with the switch against two with it off, both seatings, the same
seeded deals, lockstep, rotation, `--block-grace 0`, `GOMAXPROCS=1`, turn budget
40. Table F is `otc-desert-bloom, blc-family-matters, mkc-deep-clue-sea,
lcc-ahoy-mateys` (seeds 782800–815) and table G is `lcc-blood-rites,
dsc-endless-punishment, otc-quick-draw, dsc-miracle-worker` (782810–825).

| table | games | with the switch | share (Wilson 95%) |
|---|---:|---:|---|
| F | 32 | 15 | 46.9% (30.9–63.6) |
| G | 32 | 15 | 46.9% (30.9–63.6) |
| all | 64 | 30 | 46.9% (35.2–58.9) |

The switch fired twice, once per table (seeds 782805 T4 and 782818 T5), and those
are the only two deals the same policy won in both seatings: the switch off, both
times. The other 30 deals split, the same chair winning either way. In 782805
the switch's seat died on T5 in both seatings (12 → −1 and 13 → 0). Its Commit
went at Morska (14.80) rather than the Crawler, and the winner changed among the
other seats. In 782818 the switch's seat lived to T12 against T8, and the Fate
Unraveler's owner won. Two deals are inside the noise, and neither loss traces to
the switch's own seat playing worse.

## Strength against the pin

`boteval strength --seeds 4` (curated, the flattened dump), develop `4cb74a090`
and this branch: identical. 19 / 24 (79.2%, 59.5–90.8%), Elo +232, pairs 9 / 3 /
0 (current 8, baseline 1). Suite 2365 / 2754 on both.
