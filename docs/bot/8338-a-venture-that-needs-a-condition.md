# A venture that needs a condition is priced by the board (#8338, S75)

Eight cards venture on a trigger no reader could count: at your end step if a
creature died (Zombie Ogre) or a land entered (Wandering Troubadour), with pack
tactics (Intrepid Outlander), as the equipped creature attacks (Delver's Torch), as
their source is dealt damage (Zalto, Fire Giant Duke) or untaps (Immovable Rod), as a
creature card reaches your graveyard (Sefris of the Hidden Ways) and as you sacrifice
a Clue (Thorough Investigation). They declared nothing, so the cast was priced as
the body alone.

Their rows now declare `Ventures`, beside five new `fires` values and a condition,
`fires_if`. The catalog refuses `fires_if` beside anything but a venture, because no
other reader looks at it: a card drawn on a condition would be counted every time.

With `Config.PriceVentureConditions` (`venture_conditions.go`) each cast is worth one
venture, at the room it would enter, for each firing expected over the window. The
counts come from the board and lean low. Zombie Ogre needs another creature on the
battlefield, Troubadour a land in hand or already played, Outlander 6 power with the
creatures that could attack, Delver's Torch a creature to carry it, and Sefris
another creature of the bot's. Zalto and Immovable Rod count half a firing. The equip
choice reads Delver's Torch's venture too, in place of the flat price of an
undeclared "whenever equipped creature attacks".

Not covered:

- Radiant Solar's `{W}, Discard this card` row. Declaring it would make the bot weigh
  a venture against throwing away a 6-mana creature.
- Sacrificing a Clue with Thorough Investigation out, and activating Immovable Rod,
  were priced without the venture until `Config.PriceVentureActivations`
  (`venture_activation.go`) added it: one venture for each "whenever you sacrifice a
  Clue" row the bot controls and each of its Clues the move sacrifices, and one for a
  tap row whose source ventures when it untaps.

It needs `PriceVentureTriggers`. `BaselineConfig()` turns it off, and
`heuristic-without:PriceVentureConditions` seats today's heuristic without it. No arena
deck and no strength-suite position plays one of these cards, so there are no games to
show. `venture_conditions_test.go` holds each count with the switch on and off.
