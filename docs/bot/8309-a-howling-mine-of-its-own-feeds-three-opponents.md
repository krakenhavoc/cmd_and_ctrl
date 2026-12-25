# A Howling Mine of its own feeds three opponents (#8309, S75)

#7974 declared the `DrawStepDraws` of a row that has each player draw an
extra card in their draw step: Howling Mine, Dictate of Kruphix, Kami of the
Crescent Moon, Rites of Flourishing, Font of Mythos, Nekusar and Spiteful
Visions. #7717 (`shared_draw_engines.go`) reads it from the other side: an
opposing Mine is a worse removal target, because the bot loses its own card
with it. The bot's own cast still took the flat permanent price, which stands
for what the permanent gives its controller: Howling Mine at +0.60, Rites of
Flourishing at +1.40. At a four-seat table each of the three opponents draws
as many extra cards as the bot does. In bot135's seed 13500100 the Morska
seat cast Howling Mine on turn 2 with nothing else to do, and each opponent
drew an extra card a turn for the rest of the game.

With `Config.PriceSharedDrawCasts` (on, `shared_draw_casts.go`, one call in
`moves.go`'s cast case after `engineYieldValue`) each live opponent's cards
over the bot's next `engineTurns` turns are a gift, priced by `giftsValue` at
the opposition weights, as `symmetric_draw.go` prices Temple Bell's card for
each of them (#7764). The gift carries the bot's own triggers on those cards
(#7681: Smothering Tithe, Consecrated Sphinx), and the bot's per-draw
punishers take their life from them: those on its battlefield
(`ownPunisherDrain`, #6724) and the card's own `opponent_draw` row
(Nekusar's 1). With no payoff out, the bot holds a Mine at a multiplayer
table. With Sheoldred or its own Nekusar, it casts it. The flat price is left
as it is, since the bot's own extra card is what it already stands for.

`BaselineConfig()` turns it off; `heuristic-without:PriceSharedDrawCasts`
seats today's heuristic without it. Pinned by `judged-0748cdbe-246-s1`.
[Measurement](../bot-measurements/8309-a-howling-mine-of-its-own.md).
