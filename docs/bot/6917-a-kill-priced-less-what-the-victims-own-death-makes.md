# A kill priced less what the victim's own death makes (#6917, S75)

With `Config.PriceVictimDies` (on, `victim_dies.go`), the same kills are
worth less by the creature tokens the victim's own `self_dies` rows
declare for its controller: a printed number (Wurmcoil Engine's two 3/3s)
or a count its state gives (`tokens_counted`: Hangarback Walker's +1/+1
counters, Elenda, the Dusk Rose's power), each at the `CreatureValue` of a
token of the declared size, on the removal's scale (`RemovalConfidence`
× `removalBoost`), as a declared gift is (`net_removal.go`). An exile is
no death and keeps its full price. Before this, Feed the Swarm went at
Elenda at 24 power and made 24 lifelink Vampires (D 13005 ns), Generous
Gift went at a five-counter Hangarback Walker over a Mycoloth (C 13017
ns), and Wurmcoil Engine was the top pick of one-for-one destroy removal
in six games of six (#3615 round 12). Reveillark's returns are not
declared, so they are not counted.

`Config.PriceVictimSteals` (on, `victim_steals.go`, #7810) takes off the
same kills what a `self_dies` row that declares `steals` takes for the
victim's controller: the best creature on the battlefield that seat
doesn't control, at its board value, on the removal's scale. Keiga, the
Tide Star ("When Keiga dies, gain control of target creature") declares
it. Before this, bot58's games (#7810) killed Keiga twice with destroy
removal and its controller took a creature both times. In seed 580013
that was the bot's own Demolisher Spawn, and Keiga's seat won. An exile
keeps its full price. `heuristic-without:PriceVictimSteals` seats today's
heuristic without it.

`Config.PriceCountedTokens` (on) prices an activated row of the bot's own
whose tokens its source counts by the same token value: Twitching Doll's
"{T}, Sacrifice: a 2/2 Spider for each counter" was priced at a flat token
weight that knows no size, below the Doll, and never used (#6665). It now
pays for the sacrificed Doll and the tap like any purpose-priced row.
`BaselineConfig()` turns both off; `heuristic-novictimdies` seats today's
heuristic without either.
