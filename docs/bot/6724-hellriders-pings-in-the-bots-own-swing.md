# Hellrider's pings in the bot's own swing (#6724, S75)

Hellrider deals 1 damage to the player each of its controller's
attacking creatures attacks, as the attack is declared and before any
block; with Torbran, Thane of Red Fell each ping is 3. The bot's swing
counted none of it. The card now declares
`{fires: creature_attacks, damage_defender: 1}` (ADR 0241's fourth
amendment), and with `Config.AttackPings` (on, `attack_pings.go`)
`lethalCombatWith` adds, for each such row the bot controls,
`damage_defender` for each attacker it declares, amplified as damage
from the row's source. The source need not attack, and a token put
onto the battlefield attacking fires nothing. As with the attack pumps,
it counts only while the attack is still to come. `firingRowYield` and
`Priced` read nothing from the row, so Hellrider's cast is priced as
before. `BaselineConfig()` turns it off; `heuristic-noattackpings`
seats today's heuristic without it.
