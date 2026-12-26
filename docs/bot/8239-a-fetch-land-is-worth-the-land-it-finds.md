# A fetch land is worth the land it finds (#8239, S75)

`Config.FetchCountsItsLand` (`fetch_own_land.go`, in `config_lands.go` after
`PriceFetchLandfall`; off in `BaselineConfig` and as
`heuristic-without:FetchCountsItsLand`). It follows
[#3146's fetch pricing](3072-landfall-payoffs.md).

**What was wrong.** A fetch's activation was the flat `ActivateBase`, plus its
landfall payoffs, minus its life. Only the lands *beyond* the one it sacrifices
counted as ramp, as if the fetch were a land like any other. But Windswept Heath
taps for nothing, so the land it finds is a mana the bot didn't have. Nothing
priced that. The 1 life was priced at the life the strongest opponent's attack
leaves (#7117, `declared_life.go`), quadratic under `DangerLife`: with a big
attacker on the table, that's priced as the bot's last point. So under any
pressure the fetch went negative and made no mana for the rest of the game.
bot124's Marsh Flats at 8 life beside an 18-power board was −3.42 in every
window, and was never cracked (seed 12400003, rounds 11–13). Windswept Heath at
13 life was −1.42 (seed 12400103, round 9).

**What it does now.**

- The first land a fetch puts down counts `ManaSource`, as the lands beyond it
  already did.
- Its point of life is charged at the bot's life now: `costValue`'s price, less
  the `LifePayoff` proxy, as for any declared row. #7117's attack reading stays
  only where that point is what puts the bot in reach (10 life facing 9 power).

So a fetch is cracked at 8 life or more and waits at 7 and under. *When* it is
cracked is still up to the hold rules: the end step before the bot's turn, or
after a landfall payoff is cast. A fetch that taps for mana itself (Myriad
Landscape) gets neither change.

Measured in
[`../bot-measurements/8239-a-fetch-land-is-worth-the-land-it-finds.md`](../bot-measurements/8239-a-fetch-land-is-worth-the-land-it-finds.md).
