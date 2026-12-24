# A printed draw for each player (#7764)

`Config.PriceFixedSymmetricDraws` (`symmetric_draw.go`; off =
`heuristic-without:PriceFixedSymmetricDraws`). A purpose can now declare
`EachPlayerDraws`, a printed number of cards each player draws, beside
#6714's `EachPlayerDrawsX`. `symmetricDrawValue` prices it the way it prices
Folio of Fancies' X: the bot's cards by its hand room, and each live
opponent's cards as a gift. Temple Bell declares 1 and Vision Skeins 2.

Found by data62 (#3615 round 11) on develop `d48e9d78a`. Temple Bell got the
flat activation price (+0.50). In seed 7930800 (four seats) it was tapped
three times, at 7 and 3 life. In seed 7930705 (a duel) it was tapped on five
turns running.

## Replays

The recorded windows were replayed with the row's new declaration added:

| window | develop | branch |
|---|---|---|
| 7930800 round 9, seat 3's end step, bot on 7, three opponents | Temple Bell, +0.50 (`leftover mana`) | pass (−0.60) |
| 7930705 rounds 7, 8 and 11 (duel), bot with 0–1 cards | Temple Bell, +0.50 | pass (−0.60) |

## Head to head

Against the switch off, lockstep, `--block-grace 0`, `GOMAXPROCS=1`, turn
budget 40, 40 life. Every deal was played in both seatings.

| tables | games | decided | on wins | share | 95% CI | Elo | deal pairs on / off / split |
|---|---:|---:|---:|---:|---|---:|---|
| four seats, two on and two off: the four LCC precons (seeds 7950000–011), and group-hug, lcc-veloci-ramp-tor, mkc-blame-game, lcc-ahoy-mateys (seeds 7951000–011) | 48 | 48 | 26 | 54.2% | 40.3–67.4% | +29 | 3 / 1 / 20 |
| duels on both deck orders: lcc-ahoy-mateys vs lcc-blood-rites (seeds 7952000–023), group-hug vs lcc-explorers-of-the-deep (seeds 7953000–023) | 192 | 192 | 95 | 49.5% | 42.5–56.5% | −4 | 27 / 28 / 41 |

Four four-seat games (seeds 7950004 and 7951005, in both seatings) stalled
when run beside lint and a strength run, with memory short. They were played
again alone and ended normally in 33–41 s. The table uses those results.
Both results are within noise. The four-seat share leans the fix's way.

## Strength

`boteval strength --seeds 8` (curated) against the pin (`7f9090ce8b6f`):

| build | wins | share | 95% CI | Elo | pairs current / baseline / split | suite |
|---|---:|---:|---|---:|---|---|
| develop `8a3b27767` | 32 / 48 | 66.7% | 52.5–78.3% | +120 | 12 / 4 / 8 | 2342 / 2751 |
| branch | 32 / 48 | 66.7% | 52.5–78.3% | +120 | 12 / 4 / 8 | 2342 / 2751 |

Every game had the same winner on the same turn, and the suite had no new
misses.

Decks come from the `work/s82-cards` dump, with its 35 `reversible_card`
printings flattened.
