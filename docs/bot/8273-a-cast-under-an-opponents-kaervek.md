# A cast under an opponent's Kaervek costs its mana value (#8273, S75)

Kaervek the Merciless deals damage equal to a spell's mana value to any
target whenever one of its controller's opponents casts it. Its row declared
only that target (`damage_is_cast_mv`, #7213), so the bot priced its own
casts as if the trigger were not there. In bot128's seed 12800203, round 9,
heuristic1 on 7 life cast Beast Whisperer (4 to its face) and then Myr
Battlesphere at 3, whose 7 killed it. Passing kept it alive with its board.

The row now also declares `fires: opponent_cast`, the frequency Rhystic Study
and Esper Sentinel use. With `Config.PriceCastPunishers` (`cast_punisher.go`,
one call in `moves.go`'s cast case beside #7061's `chargeOwnCastLife`) each
opposing `opponent_cast` row whose target takes the cast's mana value charges
that mana value at the bot's life price (`LifeCostValue`), since its
controller may aim it at the caster, as `draw_punisher.go` charges Orcish
Bowmasters' damage for a draw. A cast whose charge is all the bot's life is
refused like any other suicide, and the leftover-mana rule leaves such a cast
in the danger zone alone (`dearOwnCastLife`). The bot's own Kaervek charges
nothing. Punishers that filter by spell kind or mana value (Kambal, Eidolon of
the Great Revel, Pyrostatic Pillar, Ruric Thar) declare nothing yet.
`BaselineConfig()` turns it off; `heuristic-without:PriceCastPunishers` seats
today's heuristic without it.
