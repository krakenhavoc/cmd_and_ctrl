# Living Death, by whose creatures come back (#6923, S75)

Living Death had no declared purpose and was cast at a flat 1.80. It now
declares a Sweep that sacrifices every creature (priced as any sweep,
with [#6712's drains](6712-a-wipe-that-sets-off-the-opponents-death-drains.md))
and `returns_graveyard_creatures`. With `Config.PriceMassReturns` (on,
`mass_return.go`) the cast adds each seat's returned board (its
graveyard's creature cards, as `ScoreEval` reads the change), and pays
`LifeCostValue` of the damage the opponents' declared `creature_enter_payoff`
rows deal the bot as those creatures enter: a payoff that survives the
sacrifice (Purphoros while it is not a creature) sees each of its
controller's returns, and a returning payoff (Witty Roastmaster) each of
the others, since they enter together (CR 603.6a), when its view carries its rows. A loss that is the
bot's life refuses the cast. Before this, the bot cast it right after
Day of Judgment had filled an opponent's graveyard, and six returns into
Purphoros and Witty Roastmaster killed two seats (lost game A 13012 sw,
#3615 round 13). `BaselineConfig()` turns it off;
`heuristic-nomassreturns` seats today's heuristic with the returns
priced at nothing.

A graveyard card's view carried no ability rows until #6699 (a face-up
one now does, and its own rows are read first), so a returning payoff
counted nothing at first. With `Config.RememberEnterPayoffs` (on,
`mass_return.go`) the policy keeps, for the game and seat, the
`creature_enter_payoff` damage each card name declared when it last saw
the card's rows (on the battlefield, in its hand or on the stack), and a
returning graveyard card with no rows of its own is read by its name: a
Witty Roastmaster that died to the Day of Judgment counts. A card never
seen with its rows (milled, or discarded from an unseen hand) still
counts nothing. The map is replaced on write, so a decision's state never
sees it change. `heuristic-noenterseen` seats today's heuristic with the
switch off.

**A return of the bot's own graveyard with nothing in it** (#7709,
`OwnReturnReadsGraveyard`, `own_graveyard_return.go`): a spell that
declares `ReturnsOwnGraveyard` (the sweep class it returns from its
controller's graveyard: Redress Fate's `artifacts_and_enchantments`) is
priced below passing when the bot's graveyard holds no such card, and its
miracle reveal ("Reveal Redress Fate for its miracle cost {3}{W}?") is
declined. With a card to return it is priced as before. Measurement:
[7709](../bot-measurements/7709-own-graveyard-return.md).
