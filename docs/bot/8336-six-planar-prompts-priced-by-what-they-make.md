# Six planar prompts priced by what they make (#8336, S75)

bot139's 24 Planechase games (#3615) saw six planar prompts reach no reader.
Every answer scored the same, so the enumerator's first was taken whatever the
board. Now four of them are priced, and two are left as they were, for the
reasons below.

- **High and Dry Black Market**: "choose up to five ♦ worth of modes" (♦ a
  Treasure, ♦♦ a card, ♦♦♦ a 3/2 Shapeshifter). The first option, "1 card
  drawn, 1 Shapeshifter", always won. With `Config.PriceBlackMarketModes`
  (`planar_prompts.go`), each option is priced by what it makes. A card is
  worth the Hand weight. A Shapeshifter is priced as the board prices a 3/2
  changeling token (`tokenBodyValue`). A Treasure is worth a mana source for
  each mana the hand is short of its dearest card, and a quarter of that past
  it.
- **Two Streams Facility**: "green anchor or red waterfall". Green anchor
  always won. With `Config.PriceTwoStreamsChoice`, the anchor's extra land drop
  is worth a mana source for each land in hand past the turn's own drop, at
  most two. The waterfall's +2/+0 and haste is worth half of two power's board
  price for each of the bot's creatures that can attack.
- **Circus of the Sun**: "return any of those creatures to your hand and draw
  cards equal to each one's power". Every answer scored 0.5, so nothing was
  returned. With `Config.PriceCircusReturns`, each named creature is priced as
  #7952's own return is (`ownReturnGain`), for the cards its power draws.
- **Ketria**: "a vigilance, menace, or trample counter". Vigilance always won.
  `effects.PutChosenCounterOn` now marks each option's keyword (`Grants`,
  `GrantsTo`, `GrantsStays`) when every option is a keyword counter. So #7834's
  `Config.PriceKeywordCounters` prices it, as it prices The Night of the
  Doctor's counters. T-45 Power Armor's menace, trample or lifelink is marked
  the same way. A mix with a +1/+1 counter (Assaultron Dominator) stays
  unmarked, because only its keywords would be priced.
- **The Pit** is left unpriced. Its first option is the 3/3 flying Angel. The
  6/6 Demon's upkeep "sacrifice another creature; if you can't, it deals 6
  damage to you" costs a creature or 6 life every turn, which is more than its
  extra power is worth on nearly any board.
- **Interplanar Tunnel** is left unpriced. The heuristic has no price for a
  plane, so it can't rank the revealed ones. What a plane's statics and chaos
  are worth to the bot is #8337.

`BaselineConfig()` and `heuristic-without:<switch>` turn each switch off. The
games are in
[8336-six-planar-prompts](../bot-measurements/8336-six-planar-prompts.md).
