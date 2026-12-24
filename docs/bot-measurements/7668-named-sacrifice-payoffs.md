# "You may sacrifice" payoffs nothing declared (#7668, S75)

`Config.PriceNamedSacrificePayoffs` (`named_sacrifice_payoff.go`);
`heuristic-without:PriceNamedSacrificePayoffs` turns it off. A trigger that
asks "you may sacrifice X" is priced from its row's `SacrificePayoff`, and
with none declared "choose nothing" won every time: Bolg of the North was
declined in 22 of 22 prompts over data52's 264 games. `SacrificePayoff` gains
`Damage`, `DamageTo` (only a creature, or only an opponent or planeswalker),
`DestroysCreature` and `Counters`, and 19 cards declare what they buy. Under
the switch a permanent that can't be targeted is no longer a reason to
sacrifice, for these payoffs and the older ones.

`TestBolgOfTheNorthOnTheRealBoard` plays Bolg's enters trigger through the
engine: a 3/1 token is given for a 5/3, and nothing is given when the only
creature to give is a 7/7 card, when the damage kills nothing, when no
opponent has a creature, and when the only victim has hexproof.

No bundled arena deck holds any of the 19 cards, so the first row is a deck
made for this run and not kept: six Bolg, four each of Cavalier of Night,
Undercity Eliminator, Fireblade Artist, Dahar Master and Undercity Scavenger,
ten Dragon Fodder, and vanilla creatures. It has far more of these prompts than
a real deck does, so it shows that the answers are better, not how much a
player's deck gains.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against the switch off, that deck in all four chairs | 766800–766823 | 48 | 37 / 11, 77.1% (63.5–86.7), Elo +211; deals won both seatings 13 / 0, 11 split |
| the same, the three curated tables | 766900–766907 | 48 | 24 / 24, 50.0% (36.4–63.6); every deal split |
| strength suite | | 2637 positions | 2175 both ways, the same misses |
