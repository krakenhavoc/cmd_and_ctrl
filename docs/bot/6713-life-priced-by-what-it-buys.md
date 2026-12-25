# Life priced by what it buys (#6713, S75)

Three ways the bot paid life for little in #3615's round 9 lost games,
all judged wrong blind. `Config.PriceLifeBuys` (on, `life_buys.go`)
prices each by what the life buys on this board:

- **An untap of its lands.** Beledros Witherbloom's "Pay 10 life: Untap
  all lands you control" declared only `value`, so it took the flat
  `LifePayoff` proxy (0.35 a point): ten life "bought" 3.5 whatever the
  mana then cast (Swiftfoot Boots at 27, Arcane Signet at 17). The row
  now declares `untaps_lands`, and the untap is worth the extra mana its
  hand spends this turn (`untapExtraSpend`: on its own turn, spells cast
  at sorcery speed, since a held instant has its mana once the lands
  untap anyway; on another's, instants and flash) at half of
  `SpellPerMana` a mana (the cards would be cast next turn, so it buys
  tempo), less the life at `LifeCostValue`.
- **A card kept for life.** Sylvan Library's "pay 4 life to keep it" was
  paid holding 8 and 10 cards, and cleanup discarded them. The confirm
  now says its yes keeps a card (`accept_keeps_card`), and with no room
  left in the hand through the next cleanup (`drawRoom` at 0 or less)
  the card is worth `drawOverflowShare` of the proxy, so the bot puts it
  back.
- **A spell's own life loss.** Feed the Swarm's "you lose life equal to
  that permanent's mana value" is in its resolution, not its cost, so it
  was free: cast at 6 life on a Sun Titan, it killed its caster. The card
  now declares `loses_life_target_mana_value`, and the cast pays
  `LifeCostValue` for its target's mana value and is refused below
  `LifeFloor`.

Descent into Avernus's upkeep damage is priced by its own switch, below.
`BaselineConfig()` turns the switch off; `heuristic-freelife` seats
today's heuristic without it.
