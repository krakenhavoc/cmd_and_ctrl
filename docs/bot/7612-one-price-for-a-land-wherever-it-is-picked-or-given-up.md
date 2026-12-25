# One price for a land, wherever it is picked or given up (#7612, S75)

The bot could already read the colour a hand is short of, what a Tron
piece taps for and how a land enters off the board, but each prompt read
only some of it. With `Config.PriceLandWorth` (on, `land_worth.go`):

- **Need.** A commander's hybrid pips ask for both colours, since its
  colour identity is the deck's: beside Kaust, Eyes of the Glade
  ({R/W}{G}) Cultivate takes the Plains, not a fifth green source. {C}
  pips ask for colorless mana, which only a {C} source pays.
- **Mana.** A land picked from the top of the library or put from the
  hand counts what a Tron piece taps for beside the bot's lands, everything
  counters included, and what it adds to them. Restricted mana (Shrine of
  the Forsaken Gods) counts when a card in hand or the command zone may
  spend it and its condition holds. An unrestricted {C}{C} still counts as
  one: such a land nearly always pays for it in a way the prompt does not
  show.
- **Entry.** A land headed for the hand after the land drop is read as the
  board and the hand let it enter next turn. A reveal land reads
  `land_entry_reveals_land_types`. Off the bot's own turn a land unlocks
  only instants and flash, so an opponent's Path to Exile no longer takes
  a Forest for an elf.
- **Giving up.** A mana rock or a mana creature is priced by its colours
  as a land is, and a rock as the mana source it is while the hand needs
  mana: Korvold keeps Boros Signet, the one red and white source.
- **Hideaway.** Of the lands it looks at, the one whose colours the hand
  asks for is hidden. It stays under any spell.

`BaselineConfig()` turns it off. The numbers are in
[7612-one-price-for-a-land.md](../bot-measurements/7612-one-price-for-a-land.md).

#7266) the search reads the entry with `landEntry`, the land drop's own
resolver, so such a land pays the tapped gap when its condition fails.
`heuristic-searchentryraw` seats today's heuristic without it.

**A searched land's second landfall** (#7224, `SearchLaterLandfall`,
`search_landfall.go`). Every land a search puts down is one landfall. A
fetch land is another when it is cracked: its purpose now says so
(`fetches_lands`, `fetch_life`), since a search's options carry no ability
rows. The search adds what the bot's landfall payoffs pay for that land,
less the life. A bounce land that returns a land for this turn's unused
drop is another too, so `SearchBounceLand`'s credit now has that landfall
as well as the mana source. With no payoff out neither price changes.
`heuristic-searchlandfallblind` seats today's heuristic without it.
