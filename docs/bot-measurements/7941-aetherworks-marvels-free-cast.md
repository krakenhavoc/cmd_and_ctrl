# Aetherworks Marvel's free cast off the top six (#7941, S75)

`Config.PriceFreeCastTopCount` (`unused_rows.go`'s `freeCastCountValue`;
off = `heuristic-without:PriceFreeCastTopCount`). It comes with an
additive purpose, `FreeCastTopCount` (wire `free_cast_top_count`), which
extends #7041's `FreeCastTop`: a fixed number of top cards, and no
mana-value cap unless `FreeCastMaxManaValue` is set. Aetherworks Marvel's
row declares 6.

**The miss.** In #3615 judged62's 24 games Marvel was offered 34 times
and activated 0 times. Its row declared only `answers: value`, so six
energy at `Weights.Energy` and the tap left it at −1.30 in every window,
under passing even in the bot's own main phase. With the switch on, the
look is worth the chance of a spell among the six cards (the library's
nonland share, 0.6 a card) times a five-mana free cast at a discover's
price: +2.69 before the costs and +0.89 after them, in the unit test's main phase.

**Head to head**, two seats each, both seatings (A,B,A,B and B,A,B,A on
the same seeds), rotation, lockstep, `--block-grace 0`, turn budget 40,
`GOMAXPROCS=1`, on develop `30cde900d` (#7907) plus this commit. Decks
come from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened.

| table | seeds | games | switch on wins | Wilson 95% | deals won by one policy in both seatings |
|---|---|---:|---:|---|---|
| judged62's T3: blc-peace-offering, otc-grand-larceny, mkc-deadly-disguise, lcc-ahoy-mateys | 7941000–015 | 32 | 16 (50.0%) | 33.6–66.4 | none |
| otc-grand-larceny, dsc-jump-scare, lcc-veloci-ramp-tor, m3c-graveyard-overdrive | 7941100–115 | 32 | 17 (53.1%) | 36.4–69.1 | 1, switch on |
| **both** | | **64** | **33 (51.6%)** | **39.6–63.4** | **1, switch on** |

Marvel's activation, over the 64 games:

| | offered | activated |
|---|---:|---:|
| switch on | 37 | 3 |
| switch off | 321 | 0 |

With the switch on, each activation spends the energy the next one
needs, so Marvel is offered far less often. The 34 declined offers came
while the stack was busy or outside the bot's own main phase. There the
look (+0.89 in its own main phase, after the six energy and the tap) stays under the
higher bar a move needs.

**Strength suite:** 2485 of 2752 with the switch on and off (pin 825), no
position changed. No suite position holds a Marvel with six energy.

**What the games can't show:** only otc-grand-larceny holds Marvel, and
reaching six energy takes six of its own permanents dying. It was
activated 3 times in 64 games, so the win share can't move much. The
change is kept because it removes a clearly wrong decision, an engine
never used, with no regression.
