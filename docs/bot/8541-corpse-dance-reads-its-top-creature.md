# Corpse Dance is priced by its top creature card (#8541, S75)

Corpse Dance and Shallow Grave ("Return the top creature card of your
graveyard to the battlefield. That creature gains haste until end of turn.
Exile it at the beginning of the next end step.") declared only
`combat_grant` and `makes_blocker`, so the cast was a flat +0.60 (+0.10)
whatever the graveyard held. Bot194's audit (#8528) saw Corpse Dance cast
into an empty graveyard on seed 19400012 turns 2, 4 and 6, and priced the
same with Noxious Gearhulk on top.

The cards now declare `returns_top_creature_for_turn`
(`Purpose.ReturnsTopCreatureForTurn`, additive, refused off the card, held
to the printed words by `cards/coverage`). With
`Config.PriceTopCreatureReturns` (on, `top_creature_return.go`):

- with no creature card in the bot's graveyard the cast is declined at
  `emptyReturnValue`, as a return of an empty graveyard is
  (`own_graveyard_return.go`);
- otherwise the cast adds what the top creature card (the last one in the
  zone) does for the turn, as Whip of Erebos's one-turn return is priced
  (`reanimate_engine.go`): its hasty attack, its enters effects and enters
  removal, the bot's own creature-enter payoffs, and a block that stops a
  lethal commander. It isn't credited the permanent: that is exiled at the
  next end step.

Off (`heuristic-without:PriceTopCreatureReturns`, and `BaselineConfig()`)
the flat price stands. Measured in
[8541-corpse-dance-reads-its-top-creature](../bot-measurements/8541-corpse-dance-reads-its-top-creature.md).
