# Token doublers, first-main triggers and enters steals (#7654, S75)

Three judged windows were missed because the view said nothing about what a card
does. Each has a new purpose declaration and a switch that prices it, on in
`DefaultConfig()` and off in `BaselineConfig()`. What each does is in
[`../bot.md`](../bot.md).

| position | declaration | switch | before | with the declaration stamped |
|---|---|---|---|---|
| `judged-7ddcad76-1364-s3` | `doubles_tokens`; Felidar Retreat's `landfall_payoff` | `PriceTokenDoublers` | Voice of Victory 1.905, Parallel Lives 1.300 | Parallel Lives 2.970 |
| `judged-56b7c265-707-s3` | `fires: your_first_main` | `PriceFirstMainRows` | Garruk's Uprising 2.000, Black Market Connections 0.900 | Black Market Connections 3.860 |
| `judged-6bcbd4d5-803-s1` | `enters_steals`, `enters_steals_up_to_x` in `kicked` | `PriceEnterSteals` | Thieving Skydiver 2.895, kicked or not | kicked for X=4 7.557 |

`server/internal/aiseat/suite/issue7654_test.go` loads each position, stamps the
declarations a live view carries now, and checks the choice with the switch on
and that it is wrong with the switch off. The frozen positions predate the
declarations, so all three stay known misses in the suite.

## Strength suite

On develop `bb5e82b69`: 2392 of 2751 before and 2392 after, with the same misses
and the same choices. No frozen view carries the new declarations.

## Head to head

Both issues' switches were measured together, on `61863125e`: develop
`5bcac2861` with this change. Seeds 765400–765447, both seatings, lockstep,
rotation, turn budget 60, Wilson 95% intervals, against `heuristic-without:`
`PriceTokenDoublers+PriceFirstMainRows+PriceEnterSteals+PriceDeckingMills+DeckingMillBeforeMain+PriceSweepOpponentDamage`.
No game stalled.

| tables | games | result |
|---|---:|---|
| otc-grand-larceny, otc-quick-draw, otc-most-wanted, dsc-endless-punishment | 96 | 47 / 49 |
| dsc-death-toll, dsc-miracle-worker, lcc-blood-rites, m3c-graveyard-overdrive | 96 | 48 / 48 |
| **both tables** | 192 | **95 / 97, 49.5% (42.5–56.5); pairs 7 / 8 / 81 split** |

Every deck holds at least one card a switch prices: Black Market Connections,
Thieving Skydiver, Sower of Temptation or Chandra's Ignition. No difference is
detectable. The games do not isolate one switch and could miss a small loss.
None of the decks holds a token doubler or a card with a decking mill, so those
switches have only their tests.

Four Knocks' draw and Felidar Retreat's token are declared for both sides, so
the games say nothing about those two declarations.

The suite and the stamped positions show the choice in three windows. They do
not show that the bot wins more games for it.
