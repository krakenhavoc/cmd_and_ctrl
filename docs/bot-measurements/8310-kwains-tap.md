# Kwain's tap (#8310, bot135)

Kwain, Itinerant Meddler's tap row now declares `EachPlayerDraws: 1`, so
`Config.PriceFixedSymmetricDraws` (`symmetric_draw.go`; off =
`heuristic-without:PriceFixedSymmetricDraws`) prices each live opponent's card
as a gift, as it prices Temple Bell's (#7764). The entry is
[`../bot/8310-kwains-tap-is-a-card-for-each-player.md`](../bot/8310-kwains-tap-is-a-card-for-each-player.md).

**Found in** bot135's 32 all-heuristic four-seat games on develop `f7b774095`
(seeds 13500000 + 100·t + 0…7, lockstep, rotation, `--block-grace 0`, turn
budget 40, `--oracle-text`, `GOMAXPROCS=1`, decision log `all`; the tables are in
[8309's measurement](8309-a-howling-mine-of-its-own.md)). The group-hug seat
tapped Kwain at the flat +0.50 in an opponent's end step four times: game
1ba17e34 (seed 13500000's table) rounds 4, 5 and 6 with three opponents live,
and game b48cd414 (seed 13500200's table) round 10 with two.

| measure | develop `f7b774095` | branch |
|---|---|---|
| head to head vs `heuristic-without:PriceFixedSymmetricDraws` (`boteval strength --current heuristic --baseline …`), `group-hug, esper-control, izzet-spellslinger, mono-black-aristocrats` and `group-hug, dimir-ninjas, simic-ramp, boros-voltron`, seeds 13520000–007, both seatings, lockstep, rotation, turn budget 40, `GOMAXPROCS=2`. The switch off also unprices Temple Bell, which group-hug carries too | — | 16 / 32, 50.0% (33.6–66.4), Elo +0. Deals won by the same side in both seatings: 0 for the change, 0 for develop, 16 split. 0 stalls |
| `boteval strength --seeds 4` against the pin `7f9090ce8b6f` | 15 / 24 decided, 62.5% (42.7–78.8), Elo +89, pairs 5 (4/1) / 7 split | identical game by game (24 of 24) |
| strength suite | 2665 / 2870 | 2666 / 2871 (+`judged-1ba17e34-508-s3`), 0 new misses |

Kept because it removes a clearly wrong decision with no regression: a tap that
gives each opponent a card for the bot's one, with no payoff of its own out. The
games can't show a win-rate change. Only the group-hug deck carries Kwain, and the
curated tables don't.
