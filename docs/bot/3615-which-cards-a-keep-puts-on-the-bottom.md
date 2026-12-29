# Which cards a keep puts on the bottom (#3615)

After the free mulligan a keep puts a card on the bottom for each
further mulligan (CR 103.5, ADR 0168). The pick is a choose_cards over
the bot's own hand, and it went through the discard's per-card price
(`valueKeptInHand`). That price has no opening in it: with nothing on
the battlefield every land keeps `DiscardLandFloor`, and a mana rock
keeps `ManaSource` (1.00), below any creature or spell. So the bot put
its ramp on the bottom (Thought Vessel under Myr Battlesphere, a Simic
Signet, Commander's Sphere, Mind Stone, Three Visits), and a hand with
too many lands kept all of them.

`Config.OpeningBottom` (`opening_bottom.go`, on; off in
`BaselineConfig` and the arena's `heuristic-oldbottoms`) prices each
answer by the hand it keeps as a whole, while the mulligans are open:
the kept lands that make mana by themselves keep `DiscardLandFloor` up
to four in a six-card hand (three in a five, two below), the next one
half of it and the rest a surplus land's price; each colour the kept
spells need and the kept lands or ramp make is worth 0.5; the cheapest
rock, dork, Signet or land search the kept lands cast by the turn after
they run out keeps at least `DiscardLandFloor` (a second one half of
it); and every other spell keeps its discard price, discounted again for
the land drops the bottomed lands no longer give it. The measurement is
in [the measurement](../bot-measurements/3615-opening-audit-mulligans-the-bottom-and-turns-13.md).

`Config.OpeningBottomSpells` (on; off in `BaselineConfig` and the
arena's `heuristic-floodbottoms`) changes two of those prices after
#3615's mull1 audit. A land past the wanted count keeps nothing while the
keep holds fewer than two spells, and a keep that already holds the
wanted lands takes no discount for the lands it bottoms: before it, a
spell's discount for being one mana further away outweighed half a land,
so six-card keeps came out as five lands and one spell (Kalonian Hydra
and Panharmonicon went under a fifth land). And a colour the kept spells
need that nothing kept makes now costs 0.5, where before each covered
colour earned 0.5: the bonus paid for the colour a spell added to the
need, so a Commander's Sphere hand kept Benthic Anomaly, a blue
seven-drop, over Talisman of Hierarchy beside two lands. The measurement
is in [the measurement](../bot-measurements/3615-mulligan-audit-mull1-kept-hands-against-the-same-hands.md).

`Config.OpeningRampCoversLand` (on; off in `BaselineConfig` and the
arena's `heuristic-rampnocover`, #6768) is the opening's side of
`Config.RockCoversLand`: a keep of six or more that holds ramp its lands
cast early (the ramp `openingRamp` keeps at a land's floor) counts it as
the last of its four wanted lands, so the fourth land is a surplus land
and there is no half-price fifth. Before it, seed 123048 (boros-voltron,
one mulligan) kept four lands, Sol Ring and Sword of Vengeance and put
Swords to Plowshares, its only answer, on the bottom: Swords keeps its
mana value, 1, below a fourth land's 2.5. It now bottoms a Mountain. A
five-card keep's three lands are untouched.

`Config.OpeningRampByMana` (on; off in `BaselineConfig` and the arena's
`heuristic-rampflatfloor`, #7478) prices that ramp by the mana it makes:
a rock or dork keeps a land drop's floor for each mana it nets a turn,
at most two (`opening_ramp_mana.go`), and the piece that makes the most
is counted first, so it keeps the full floor and a second piece half.
Before it, Sol Ring and a Talisman kept the same floor and the tie went
to the answer offered first: seed 7561006 (simic-ramp, three mulligans)
put Sol Ring and Hour of Promise on the bottom and kept Talisman of
Curiosity beside Strip Mine, Forest and Field of the Dead. A land search
keeps one land drop's floor, as before.

`Config.OpeningLandsWithoutCommander` (on; off in `BaselineConfig` and
`heuristic-without:OpeningLandsWithoutCommander`, #9488) is the pick for
a seat with no commander in its command zone: a 60-card Standard or
Limited seat. `openingLandsWanted` wants four lands in a keep of six
because a Commander opening wants its fourth land for the commander.
Without one the keep wants three, and the fourth land keeps its half
price only beside a kept spell that costs more than three. Before it,
seed 268009 (`standard-goblin-rush`, 1v1, one mulligan) kept four
Mountains, Searslicer Goblin and Courageous Goblin and put Boltwave on
the bottom. It now bottoms a Mountain. A Commander seat is unchanged. The
measurement is in [the measurement](../bot-measurements/9488-standard-keeps-three-lands-of-six.md).

`Config.OpeningBottomKeepsColours` (on; off in `BaselineConfig` and
`heuristic-without:OpeningBottomKeepsColours`, #9506) keeps the colour
reading in a keep that already holds the lands it wants. Such a keep
skipped the per-spell shortfall discount, so every land it could bottom
kept the same price, and the first one offered went. That only showed on
a two-colour 60-card deck (`arena-standard-boros`, arena-only): seed
2681013 bottomed the only Plains from Plains, three Mountains, Inspiring
Vantage, Dauntless Veteran and Knight of Grace, and 2680008 bottomed
Inspiring Vantage, not a Plains, beside Sunspine Lynx and one Mountain.
Now each kept spell is still discounted by the coloured pips its kept
lands leave unmade, so both bottom the land of the colour the hand has
enough of. The measurement is in [the measurement](../bot-measurements/9506-two-colour-standard-keeps.md).

`Config.OpeningBottomKeepsDuals` (on; off in `BaselineConfig` and
`heuristic-without:OpeningBottomKeepsDuals`, #10012) breaks the tie that
is left when the keep's lands cover every colour its spells need: each
land still kept the same price, so the first went, a dual as readily as a
basic another land duplicates. Seed 31200302 (`blc-squirreled-away`, two
mulligans) bottomed Woodland Cemetery from Woodland Cemetery, Forest,
Swamp, Festering Thicket, Forest, Plaguecrafter and Eldrazi Confluence.
Now each colour past its first that a bottomed land makes costs the
answer 0.001 (four for an any-colour land such as Command Tower), so the
Forest goes. A basic costs nothing, so a tie between a basic and a spell
goes as before.
