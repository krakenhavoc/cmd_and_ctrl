# No chump under a held Fog (#3615 blocks1, S75)

After blockers are declared, `shieldSave` casts a held shield that
declares `prevent` (Riot Control, Holy Day, Moment's Peace, Fog) when
the combat damage still coming at the bot is lethal. The block planner
did not know it would: facing lethal it chumped with what it had, then
cast the Fog, which prevented the damage the chumps had died for. Zinnia,
Valley's Voice went to the command zone twice that way in blocks1's
games.

`Config.BlockHeldFog` (on, `block_fog.go`): when the damage the
declaration lets through is lethal and the bot holds such a spell at
instant speed that its open mana pays for, a block saves no life. It is
scored only for what it kills and loses, and it is not taken at all when
what it saves would end the lethal, since the Fog would then stay in
hand. A double block's half is priced the same way. A planeswalker's
loyalty is unchanged: the Fog prevents damage to the bot, not to its
walker. `BaselineConfig()` turns it off; `heuristic-chumpunderfog` seats
today's heuristic without it.

`Config.HeldFogReadsCantCast` (on, `block_fog.go`, #7252, #3615 judged25):
a Fog in hand that carries a `cant_cast` stamp is not counted. The stamp
is the cast gate's own refusal, so under the attacker's Dragonlord
Dromoka ("your opponents can't cast spells during your turn") Riot
Control never comes. Without it the bot declared no block at 26 life
facing 33 in the air and died, where Zinnia on the Ur-Dragon left it on
3. `heuristic-fogignorescantcast` turns it off; `BaselineConfig()` leaves
it off.

`Config.HeldFogPaysColors` (on, `block_fog.go`, #7801, #3615 data66): a
Fog in hand is counted only when the bot's open mana pays its cost colour
by colour (`payMana` over `manaAvailable`), not by mana value alone. In
seed 7970402, turn 8, group-hug held Fog ({G}) with one untapped Clifftop
Retreat (R or W), declared no block at 6 life facing 8 in the air and
died, where Faerie Mastermind's chump on Aetherborn Marauder left it on 3.
`heuristic-without:HeldFogPaysColors` turns it off; `BaselineConfig()`
leaves it off.
