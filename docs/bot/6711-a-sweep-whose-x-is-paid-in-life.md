# A sweep whose X is paid in life (#6711, S75)

Toxic Deluge ("as an additional cost to cast this spell, pay X life")
declares a sweep of X, and the move is priced by what −X/−X removes at
the move's X. The life is not in the move's declared cost
(`legal.MoveCost.Life` counts only fixed and Phyrexian life), and the
enumerator offers only the largest X the life allows, life − 1. Before
this the X was free: the bot paid 20 of 34 life for a Deluge whose
largest toughness on the board was 5, and 7 of 8 life into an opponent's
Cauldron of Essence, which then drained it out (#3615 round 9, five lost
games). With `Config.PriceXLifeSweeps` (on, `xlife_sweep.go`) such a cast
pays `LifeCostValue` for its X, as `pumpXLifeCost` charges a pump of X,
without the `LifePayoff` proxy, and a cast that would leave the bot below
`LifeFloor` is refused. `BaselineConfig()` turns it off.
`heuristic-freexlife` seats today's heuristic without it.

The enumerator announced such a cast once, at the largest X the life
allows (capped by `Options.MaxX`, 20), and the bot chooses among moves,
so a priced Deluge was still X=20 or nothing. A sixth enumeration hook
fills the gap (#6711): `aiseat.XOfferer`, threaded in as
`legal.Options.OfferX`, names more X values for a cast whose X is paid in
life and whose mana cost has no {X}. The enumerator offers each one
inside the move's open X range as the same cast at the same price with
another `x_value`, out of the budget the target walk left, as the
all-life and full delve payments are. With `Config.OfferXLifeSteps` (on,
`xlife_offer.go`) the heuristic names each distinct toughness of a
creature on the battlefield, the X that removes every creature that
tough or less, and the move price (the sweep less the life) picks the
smallest X that removes what the sweep is worth casting for. The card is
looked up wherever a cast can come from (#7548): the hook read only the
bot's hand and command zone, so a free cast out of exile (cascade,
discover), a graveyard (Diluvian Primordial) or an opponent's hand
(Extract Brain) still had only the largest X, and the bot paid 20 of 36
life against a largest toughness of 6. On the judged window `judged-cb617918-1012-s2` (34 life, toughnesses 3, 4 and
6) a live enumeration would offer X=3, 4 and 6 beside 20, and the bot
casts X=6; the judge preferred Austere Command for mana alone, so the
position stays a known miss (its frozen move list has only X=20).
`heuristic-maxxlife` seats today's heuristic without the hook;
`BaselineConfig()` turns it off.

The hook also names X values for a steal bounded by an X paid in mana
([#8259](8259-a-steal-bounded-by-x-is-cast-for-the-x-it-needs.md)).
It also names an X for an activation whose X is paid in energy
([#8946](8946-an-energy-x-draw-draws-the-hands-room.md)).
