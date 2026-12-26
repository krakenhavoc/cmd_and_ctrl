# Hellkite Charger's payment is priced by its combat (#8300)

`Config.PriceExtraCombatPayments` (`extra_combat_payment.go`), bot161, develop
`c34b051fa` (roll-up 107) plus the branch, 2026-12-26 UTC. The entry is
[docs/bot/8300-…](../bot/8300-hellkite-chargers-payment-is-worth-its-combat.md).

`boteval strength --seeds 4` against the pin `7f9090ce8b6f` (curated tables,
lockstep, rotation, the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened), run on develop and on the branch:

| build | games | current wins | Wilson 95% | Elo | pairs (same policy both / split) | suite |
|---|---:|---:|---|---:|---|---|
| develop `c34b051fa` | 24 | 15, 62.5% | 42.7–78.8 | +89 | 5 (4 / 1) / 7 | 2700 / 2906, 0 new misses |
| branch | 24 | 15, 62.5% | 42.7–78.8 | +89 | 5 (4 / 1) / 7 | 2700 / 2906, 0 new misses |

The two runs are identical game by game: no arena deck (curated, wide or precon)
plays Hellkite Charger, so the switch can't fire there, and the refactor of
`extraCombatValue` into `extraCombatAttacks` changes no price.
`extra_combat_payment_test.go` holds the clearly wrong decision. With the Charger
attacking a seat on 30 whose 0/10 reach wall stops it in both combats, the bot
declines the {5}{R}{R}; with the switch off it pays. Against an open seat on 10,
where the second swing is the kill, it pays.
