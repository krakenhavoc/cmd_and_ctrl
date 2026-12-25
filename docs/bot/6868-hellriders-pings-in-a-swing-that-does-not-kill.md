# Hellrider's pings in a swing that does not kill (#6868, S75)

#6955 (`attack_pings.go`, `Config.AttackPings`) counts a "creature_attacks"
row's `DamageDefender` in the kill check, so a swing the pings make lethal
is sent. A swing that kills nobody was still priced on its combat damage
alone: in round 11, A 11007 T7, Hellrider and five Goblins against three
seats with one blocker each priced the wide swing at −0.19 with six pings
not counted, and passed. With `Config.PriceAttackPings` (on,
`attack_ping_price.go`) the pings each new attacker sets off are added to
`wideValue`'s damage and to `attackValue`'s, at the rate and threat scale
of combat damage; no block stops them. `heuristic-nopingprice` turns it
off; `BaselineConfig` leaves it off.
