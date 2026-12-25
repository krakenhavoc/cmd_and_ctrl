# A swing wider than the defender's blockers (#6640, S75)

The attack price takes one attacker at a time, and the first attacker at
a seat is priced as if the defender blocked it. So a board of small
creatures sent none: four Goblins, a Beetleback Chief and a Kessig
Flamebreather sat home against a 34-life seat with one untapped 2/4.
The defender can block only as many attackers as it has creatures
(CR 509.1a). With `Config.AttackWide` (on, `attack_wide.go`), in a window
where no one attacker is worth sending, the bot weighs a whole swing at
each seat. The defender blocks as `decideBlock` would, each blocker in
front of the attacker where it gains most while that gain is positive.
The swing is worth what connects, threat-scaled as attack damage is,
less what the blocks kill, plus the blockers that die, less what sending
the swing at once costs the bot's defence until it untaps (the
crack-back [An attacker is charged what it is worth at home](6608-an-attacker-is-charged-what-it-is-worth-at-home.md)
prices, for the set). A defender those blocks would leave dead blocks to
live instead, so then only what no set of blocks can stop counts
(`lethalCombat`), and only that is a kill. Members are dropped while
dropping one raises the value, and a swing of two or more worth more than `PassThreshold` is
sent like a race plan, one declaration per window, and finished before
anything else is declared. `BaselineConfig()` turns it off;
`heuristic-nowide` seats today's heuristic without it. The measurement
is in [the measurement](../bot-measurements/6640-a-swing-wider-than-the-defenders-blockers.md).

With `Config.WideFindsGangKill` (on, `attack_wide_gang.go`, #7988) the
defender in that model also gang-blocks. After the one-to-one blocks,
each attacker left unblocked is tried from the one worth most down
(`attackerWorth`, the commander's tax included), and `anchoredGang` (the
race's gang, #7545 and #7845) finds the cheapest group of the blockers
still free that kills it for less than it is worth. The defender makes
that block when it gains by it on the one-to-one scale: the damage
stopped, plus the attacker killed, less the blockers it loses. In data75's
seed 7575205, round 14, the swing sent Yuma, Proud Protector (6/6, the
commander) beside Rumbleweed at a seat whose two first-strike Phyrexian
Golems killed it for nothing, read as "14 through". Gangs whose every
blocker dies to the attacker alone are still not looked for, as in the
race. `heuristic-without:WideFindsGangKill` turns it off; `BaselineConfig()`
leaves it off. The measurement is in
[the measurement](../bot-measurements/7988-a-gang-in-the-wide-swing.md).
