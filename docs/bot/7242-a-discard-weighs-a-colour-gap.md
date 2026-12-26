# A discard weighs a colour gap (#7242, S75)

`handKeepValue` (`card_choices.go`, #2691) discounts a nonland card in hand by
`DistanceDiscount` (0.6) for each mana it is short of casting, counting the
lands in hand as future drops. `manaShort` takes the larger of the generic gap
and the colour gap, so one missing coloured source cost the same as one missing
land of any kind.

In #3615's judged52 window `judged-9f30b188-1068-s3` (seed 7840802, round 6,
the `ta11c-12-brg` seat) Miasmic Mummy's discard threw Leaping Ambush, a
castable {G}, and kept Storm of Memories ({2}{R}{R}{R}) with the Talisman as the
seat's only red source. Storm was two mana short and two red sources short, so
it kept 5 × 0.6² = 1.80 against the Ambush's 1.00, the same as a five-drop of the
seat's colours.

With `Config.DiscardColorGapWeighs` (`discard_color_gap.go`; off is
`heuristic-without:DiscardColorGapWeighs`; `BaselineConfig` leaves it off):

- A card in the bot's hand that is **two or more** coloured sources short
  (`colorGap`, one pip per source, so it needs `ShortPaysPipsOnce`) has each
  missing source priced as two land drops: any land closes a generic gap, only a
  land of the colour closes a colour gap. Storm is four short and keeps 0.65.
- One source short is left as it was. Goldspan Dragon ({3}{R}{R}) in the same
  hand is one red source short and two mana short, and still keeps its price.
- It changes the card's own keep value (`nonlandKeepValue`), not
  `spellKeepValue`, so what a land of the missing colour is worth in hand
  (`landKeepValue`) is unchanged, and a library or graveyard pick (Entomb,
  Forbidden Alchemy) prices its cards as before.

`TestColorGapDiscards7242` (suite package) runs the frozen window with the
switch on and off. `TestThrillingDiscoveryKeepsAStrongHand` now gives its four
6/6 fliers {4}{U}{U}, the colour of its ten Islands: a hand two green sources
short is not the strong hand that test means.

The measurement is in
[../bot-measurements/7242-a-discard-weighs-a-colour-gap.md](../bot-measurements/7242-a-discard-weighs-a-colour-gap.md).
