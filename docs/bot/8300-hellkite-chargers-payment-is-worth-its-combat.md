# Hellkite Charger's payment is worth its combat (#8300, S75)

Hellkite Charger's "whenever this creature attacks, you may pay {5}{R}{R}. If
you do, untap all attacking creatures and after this phase, there is an
additional combat phase" reached the bot as a plain "you may pay" prompt. Its
default answer pays whenever the mana is there, whatever the added combat would
do.

The Charger's row now declares `extra_combat: 1` with
`extra_combat_attackers: attacked`. With `Config.PriceExtraCombatPayments`
(`extra_combat_payment.go`), the bot reads its own `pay_unless` prompt through
the row of the prompt's `source`. It prices the added combat as #8287 prices a
spell's: each creature attacking now, untapped, attacks again at the opponent it
is worth most against (`attackValue`), with `LethalBonus` when the second swing
makes a kill the turn's own swing doesn't. The payment is declined when those
attacks are worth no more than `PassThreshold`, for example when a 0/10 with
reach stops the Charger in both combats. Otherwise the tax readers after it
(a held answer's mana, the turn's plan) and the default answer stand, as before.

Left on #8300: Port Razer, Karlach and Godo's Equipment declare nothing yet and
keep the default answer. Seize the Day's one target, Moraug's landfall and
All-Out Assault's enters row need readers of their own. `BaselineConfig()` and
`heuristic-without:PriceExtraCombatPayments` turn it off. The games are in
[8300-hellkite-chargers-payment](../bot-measurements/8300-hellkite-chargers-payment.md).
