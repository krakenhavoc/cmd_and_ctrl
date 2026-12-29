# The mulligan checks for something to cast (#2693)

The heuristic keeps a hand of two to five lands (`KeepMinLands`,
`KeepMaxLands`) and digs at most `MaxMulligans` (2) times, never to five.
The engine's first mulligan is free (it redraws seven) and each one
after it draws a card fewer; nothing goes to the bottom. Counting lands
alone kept review game 2's Mountain, Exotic Orchard and five spells of
three to seven mana, and the bot missed its next two land drops.

With `KeepNeedsCast` a hand at the land floor is kept only if it holds
a spell it can cast soon: a nonland card whose mana value is at most
the lands in hand plus `KeepCastReach` (0), with its coloured pips made
by those lands. A land whose abilities name no colour (a fetch land,
Exotic Orchard) counts as any colour; a land that makes only {C} counts
as none. A hand without such a spell takes the free mulligan. When the
mulligan would cost a card the check does not apply, and the hand is
kept on its land count as before. `BaselineConfig` turns it off.

`KeepFloodNeedsCast` (#7480, on; off in `BaselineConfig` and the arena's
`heuristic-keepflood`) is the ceiling's side of it. A hand of five lands
(`KeepMaxLands`) is kept on the free mulligan only if it holds a nonland
spell of mana value four or less whose coloured pips its lands make:
something to cast by turn four. bot28's audit found five Forests, Old
Gnawbone {5}{G}{G} and Acidic Slime {3}{G}{G} kept (seed 7562003), with
no cast on the first three turns. The commander does not count (Goreclaw
costs four there). Four lands with the same spells, five lands with a
four-drop, and any mulligan that costs a card are kept as before.

`KeepMidNeedsCast` (#9929, on; off in `BaselineConfig` and the arena's
`heuristic-without:KeepMidNeedsCast`; `mulligan_mid_cast.go`) is the
same bar for the counts between: three or four lands that make mana.
Such a hand is kept on the free mulligan only beside a nonland spell of
mana value four or less whose coloured pips its lands make; a
three-land hand counts on its fourth land by turn four. bot298's audit
kept four Forests beside Nested Shambler, Plaguecrafter and Kodama of
the East Tree (seed 298002), and four Forests beside two five-drops and
Ghalta (305003). A mulligan that costs a card is unchanged.

`KeepNeedsColour` (#6653, on; off in `BaselineConfig` and the arena's
`heuristic-keepscrewed`) mulligans a hand whose lands cannot pay the
coloured pips of any spell in it, at any mana value, whatever the land
count in range and whether or not the mulligan is free, as long as it
leads to six cards or more (CR 103.5, 103.5c: the first mulligan of a
multiplayer game is free, and each later one puts a card on the
bottom). Two Plains and five black spells waits on a black source the
deck draws no faster than any land. A colourless spell (a Signet, Sol
Ring) counts as castable, as does any spell when a land names no colour
(a fetch land). Round 7's games kept 4 of the 6 such hands they were
dealt in 757 keep windows.

`KeepCountsManaLands` (#6702, on) counts, for the land floor and both
cast checks, only the lands that make mana by themselves
(`makesManaAlone`, `mulligan.go`): a land with a {T} mana ability that
costs no mana, or with no mana ability on the view (a fetch land).
Cabal Coffers ("{2}, {T}: Add {B} for each Swamp you control") and a
filter land make nothing until another source pays them, so Myriad
Landscape, Cabal Coffers and two rocks is a one-land hand. A land that
enters tapped still counts: its mana is there on the turn the hand
wants it. The ceiling (`KeepMaxLands`) still counts every land.
`KeepCountsFilterLands` (#7344, on; `filter_lands.go`) counts a filter
land after all once the hand holds a land that makes mana alone to pay
it: "{1}, {T}: Add {G}{W}" turns one mana into two, so Plains, Forest
and Sungrass Prairie are three lands' mana, not two. A land counts so
when a {T} mana ability puts out more mana than its cost takes in, so
Cabal Coffers still does not. Off is the arena's
`heuristic-filterlandsnone`.
`MulliganNoLandTo` (5) mulligans a hand with no such land while the
next hand holds at least five cards, past `MaxMulligans` and the stop
at six: seven spells and no land cast nothing. The arena's
`heuristic-oldkeeps` turns both off. `MulliganOneLandTo` (5) does the
same for a hand with exactly one such land, but only where those stops
would keep it (two mulligans taken, the first free, or the next hand at
five); before them the land floor already ships it. A one-land six waits
on its draws, and the judge shipped both kept in round 11's wide-table
losses (Forest and Llanowar Elves; a lone Swamp). Off is the arena's
`heuristic-keeponeland`. `KeepTwoLandsNeedRamp` (off;
`heuristic-shiptwolands`) ships a hand at the land floor with no rock,
dork or land search its lands can cast on the free mulligan; see
[the measurement](../bot-measurements/6702-openings-and-mulligans-round-11.md)
for why it stays off. `KeepCountsFastMana` (#7479, on;
`mulligan_fast_mana.go`) counts, once the mulligan costs a card, one
land that makes mana, a rock of mana value one or less that nets two
(Sol Ring) and a second mana source those two cast by turn two as two
lands: that hand has four mana on turn two without a land drop. Seeds
7557000, 7560000 and 7556009 shipped Forest, Sol Ring and Arcane Signet
when keeping was still seven cards, and kept six or five. The free
mulligan is unchanged, and so are Sol Ring with no second source and a
lone Llanowar Elves. Off is the arena's `heuristic-shipfastmana`.
