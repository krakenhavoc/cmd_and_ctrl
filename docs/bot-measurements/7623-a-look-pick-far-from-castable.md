# A look's pick far from castable is discounted per mana (#7623, S75)

`Config.LookPickFarDiscount` (`library_pick.go`, inside `libraryPickValue`;
off = `heuristic-without:LookPickFarDiscount`). On in `DefaultConfig`, off in
`BaselineConfig`.

**What changes.** #7147's `LibraryPicksByHand` prices a card taken from a
look into hand (Dragonlord Ojutai, Dig Through Time, Professor Onyx's +1) at
its keep value in hand, then gives back all but one `DistanceDiscount` step
for a card the bot can't cast yet: "a card taken is kept until it can be
cast". That step is the same for a card two mana short and one seven short.
With the switch, a card at most two mana short (counting the lands in hand
as drops) keeps the one step, and each mana past that costs another 0.60.

**The window** (bot48's evidence on #7623, develop `d48e9d78a`). Seed
7880005, turn 5, dsc-death-toll with four lands: Professor Onyx's +1 took
Worldspine Wurm (11 mana) over Nightmare Shepherd, castable, and Convert to
Slime. Seed 7880000, turn 13: the same look took the Wurm over Deluge of Doom
and a Swamp with nine cards in hand. `TestALookPassesAnElevenDropAtFourLands`
is the first: with the switch it takes the Shepherd; off it takes the Wurm.
`TestALookKeepsTheNearBigCard` guards a five-drop at four lands and a land in
hand, which is unchanged.

| run | games | branch wins | share (95% CI) | pairs same (on/off) / split | suite |
|---|---:|---:|---|---|---|
| head to head vs `heuristic-without:LookPickFarDiscount`, `dsc-death-toll, azorius-counters, dsc-death-toll, azorius-counters` (each policy holds one of each in each seating), seeds 9595200–215, both seatings, `--rotate --lockstep --block-grace 0`, turn budget 40, `GOMAXPROCS=1` | 32 | 16 | 50.0% (33.6–66.4%) | 0 / 16 | — |
| bot48's table `m3c-graveyard-overdrive, mkc-revenant-recon, dsc-death-toll, golgari-reanimator`, seeds 7880000–007, one seating, a firing count only | 8 | — | — | — | — |
| `boteval strength --seeds 2` vs the pin, develop `8c583e70d` | 12 | 9 | 75.0% (46.8–91.1%), Elo +191 | 5 (4/1) / 1 | 2602 / 2820 |
| the same, the branch | 12 | 9 | 75.0% (46.8–91.1%), Elo +191 | 5 (4/1) / 1 | 2602 / 2820, 0 new misses, the same 218 known misses |

**The switch never fired in these games.** The decision logs hold 70 look
picks into hand (64 in the head to head, 6 at bot48's table), and none picked
a nonland card more than two mana short, on either side. So every head to
head game had the same winner on both sides of the switch, and the 16 splits
are the decks. It is kept because it removes a clearly wrong decision that
bot48's 24 games showed twice, and changes nothing measured.
