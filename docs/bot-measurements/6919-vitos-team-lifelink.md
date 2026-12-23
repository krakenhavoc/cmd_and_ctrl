# Vito's team lifelink (#6919, S75)

#3615 round 13's lost games found Vito, Thorn of the Dusk Rose's team
lifelink priced at −0.30 in all 15 windows it was offered on table D: a
keyword-only team pump held for the blocks and then priced by the power
it adds. With `LifelinkTeamDrain` it is the damage the attack deals, as
life, plus Vito's drain of that life, counted toward the kill
(`lifelink_drain.go`). `judged-2f9f25f3-2068-s2` is D-13011-sw R11
replayed: six attackers, 33 power, unblocked into a seat at 60; the bot
now activates Vito (+39.36) where it passed.

The three issue deals, replayed on develop `a50bef6da` with the issue's
lineup (table D, the current heuristic in the odd chairs against the
pin, rotation as `boteval strength`), without and with the change:

| deal | without | with |
|---|---|---|
| D-13001-sw | baseline1 wins, turn 23 | **current0 wins, turn 12** (Vito activated R10–R12) |
| D-13011-sw | baseline3 wins, turn 13 | **current2 wins, turn 11** (activated R11, +39.36) |
| D-13012-sw | baseline2 wins, turn 18 | **current3 wins, turn 14** at 101 life |

Head to head on table D, `heuristic` against `heuristic-nolifelinkdrain`,
seeds 13000–13039, both seatings: 40 / 40 (50.0%, 39.3–60.7), every
pair split. Mardu Vampires won 24 of its 40 games for either policy; the
mirror cannot show a swing the deck already decides.
