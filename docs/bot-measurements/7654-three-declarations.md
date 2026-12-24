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

**Not run yet.** Games against
`heuristic-without:PriceTokenDoublers+PriceFirstMainRows+PriceEnterSteals` go
here: decks, seeds, count and result with its Wilson interval.

The suite and the stamped positions show the choice in three windows. They do
not show that the bot wins more games for it.
