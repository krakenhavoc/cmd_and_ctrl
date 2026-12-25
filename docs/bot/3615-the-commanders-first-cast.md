# The commander's first cast (#3615, S75)

Every cast of the commander adds `CommanderBonus` (1.50) to its price:
it is the deck's best card and it comes back when it dies. While the
bot's own commander has never been cast,
`Config.CommanderFirstCastBonus` (1.50) is added on top (`fuel.go`,
`firstCommanderCast`, read off the seat's `CommanderCasts`). A recast
pays tax and keeps `CommanderBonus` alone, so the plan's "two spells
over the taxed commander" is unchanged. Before it, the curated decks'
commanders went uncast in a fifth of seat-games and waited a turn or
more in another third, outbid every main phase by a card of the same
cost with a bigger body. `heuristic-nocommanderfirst` turns it off in
the arena; `BaselineConfig` leaves it off.
