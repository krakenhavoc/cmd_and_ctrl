# A block priced by what its cards are worth (#6611, S75)

`decideBlock` priced both sides of a block by `CombatValue`, the body
alone. A 2/2 Thopter token would not trade with Selfless Spirit (2/1
flying, a card), a 1/1 Thopter token would not trade with Third Path
Iconoclast, and Doomed Traveler would not chump a 3/3 Ooze at 21 life
though its death makes a 1/1 flying Spirit. With
`Config.BlockTradesByCard` (on, `block_value.go`):

- the attacker a block kills is worth the larger of its body and its
  board value (`permanentValue`, which counts its ability rows), so
  killing an engine is worth more than killing its stats;
- a nontoken blocker the bot loses costs the larger of the two as well,
  so a utility creature such as Oracle of Mul Daya is not traded for a
  vanilla body at 37 life;
- a creature token costs `Config.TokenLossShare` (0.6) of its body: it
  is no card, and the decks that make tokens make more;
- a creature with a row that triggers when it dies costs its body less
  a drawn card (`Weights.Hand`), never below zero: its abilities are
  cashed, not lost.

The last reads `ability_rows[i].dies`, a flag on the wire since #6611:
`game.TriggeredAbility.Dies`, set by `effects.WhenThisDies` and
`effects.WhenThisEntersOrDies` and projected like `exert`. #4316's rule
stands: a block that kills nothing still has to save more life than the
blocker costs. `BaselineConfig()` turns it off; `heuristic-blockbodies`
seats today's heuristic with it off. The measurement is in
[the measurement](../bot-measurements/6611-blocks-priced-by-their-cards.md).

With `Config.BlockKillsYield` (`block_value.go`, #7141), the attacker a
block kills is also worth what its declared firing rows would yield its
controller, read as `Config.PriceOpposingYield` reads a removal target
(`opposingYield`). Before it, an engine creature's kill was its board
value, which counts a row as a flat utility: in #3615's judged24
(`judged-6c71faf3-969-s2`) Eternal Witness, its enter trigger spent, let an
attacking Esper Sentinel through rather than trade with it. The catalog now
declares Esper Sentinel's tax draw `{fires: opponent_cast, draws: 1}`, as
Rhystic Study's (its first noncreature spell each turn, within the one cast
per opponent a turn cycle that `opponent_cast` already counts), so a removal
target and the bot's own cast read it too. `heuristic-blockkillbody` turns
the block read off; `BaselineConfig()` leaves it off.
