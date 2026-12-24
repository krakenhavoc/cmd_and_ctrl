# Sweeps counted in the graveyard (#6755, S75)

Deluge of Doom (−X/−X, X the card types among the cards in its caster's
graveyard) declared `AmountIsX` and announces no X, so the heuristic read
X = 0 and never cast it: 0 of 17 seat-games of `dsc-death-toll`, 210
offers, on the Duskmourn precon table. Two new `amount_counted` values,
`card_types_in_your_graveyard` (Deluge of Doom) and
`permanent_cards_in_your_graveyard` (Terror Tide), are counted on the
bot's own graveyard under `CountSweeps` (#6703's switch;
`heuristic-nosweepcounts` turns both off). Two strength positions
(`counted-sweep-b2753bb9-861-s2`, `counted-sweep-c8c46d3b-1585-s0`,
area `targeting`) pass; develop and the pin cast nothing there.

Measured on develop `98c3df32e`, the dsc precon table, both seatings,
