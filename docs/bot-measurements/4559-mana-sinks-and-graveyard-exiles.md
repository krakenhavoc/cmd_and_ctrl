# Mana sinks and graveyard exiles (#4559, S75)

`heuristic-nomanasink` is today's heuristic with `SinkManaLast` and
`PriceGraveyardExile` off. Compare it with `heuristic` on the same seeds
and rotated chairs; the curated `boros-voltron` and `mono-white-weenie`
decks hold Lion Sash. Decision logs show a sink taken last with the
reason suffix `mana sink last`; count Sash activations made while a cast
that cleared the bar was on offer, and the exiled card's owner and type.

The unit tests (`heuristic/mana_sink_test.go`) cast a cheap creature
before the Sash's exile, take the exile once nothing else clears its
bar, order exile picks as an opponent's creature, their land, the bot's
own creature, their instant, and cast a cheap instant before the sink in
the end step before the bot's turn, and hold the sink in the bot's own
upkeep for the main phase. The ungated whole-engine test
(`aiseat/mana_sink_bot_test.go`) gives the bot the real Lion Sash, two
Plains and Mother of Runes in hand: backed out, it exiles its own
Baneslayer Angel twice (priced +8.09 as recursion) and never casts
Mother; with the change it casts Mother, then exiles the opponent's Sun
Titan with the other {W} and the Sash gets its counter.

No arena comparison was run with the change: the curated decks need a
Scryfall dump the authoring machine did not have, and the synthetic
battle decks hold no graveyard-exile sink. The labelled position suite
kept its agreement.
