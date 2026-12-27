# A graveyard exile that pays its owner (#8220)

**`Config.GraveyardExilePaysPayoffs`** (`aiseat/heuristic/graveyard_exile_payoffs.go`;
without it: `heuristic-without:GraveyardExilePaysPayoffs`).

Two things were wrong when the bot exiled cards from graveyards.

**The pick.** Ghost Vacuum's "{T}: Exile target card from a graveyard." declared
nothing, so the bot read a card in its own graveyard as one it would get back,
and exiled its own Deadeye Navigator at +9.45. Nineteen cards now declare
`ExilesFromGraveyard` on such a row, and `Config.PriceGraveyardExile` (#4559)
prices the pick by what the exile takes away: the bot's own card is a cost.

**The price of the exile.** Syr Konrad, the Grim deals 1 damage to each opponent
whenever a creature card leaves his controller's graveyard. At 8 life, the bot
exiled every graveyard with Sentinel Totem at +9.00 while Konrad's controller had
five creature cards in theirs. The price counted the cards taken
(`Config.HoldGraveyardExileRows`, #8219) and not the 5 damage.

With the switch, the exile is charged what each opposing `graveyard_leave_payoff`
row takes from the bot, at `LifeCostValue`, and refused if that would take the bot
below `LifeFloor`. These are the rows #6767 reads for an exile already on the
stack. Two exiles are charged:

- a one-shot exile of whole graveyards (Tormod's Crypt, Sentinel Totem, Relic of
  Progenitus);
- a declared pick of one graveyard card, by an ability or a spell.

What the same rows take from the other opponents is not credited, even when it
would kill one. A kill's and a sweep's death drains (#6917, #6712) are priced the
same way. Bojuka Bog's own trigger is not charged.

The games are in
[8220-a-graveyard-exile-that-pays-its-owner.md](../bot-measurements/8220-a-graveyard-exile-that-pays-its-owner.md).
