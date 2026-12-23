# Grist's −2: an activated row's optional sacrifice (#7081, S75)

`Config.PriceRowSacrificePayoffs` (`row_sacrifice_payoff.go`);
`heuristic-norowsacpayoffs` turns it off. Found by #3615's precons4 sweep:
Grist, the Hunger Tide's "−2: You may sacrifice a creature. When you do,
destroy target creature or planeswalker." declared nothing, priced −0.30
and was taken in 0 of 251 windows on dsc-death-toll and
atraxa-superfriends. The row now declares
`SacrificePayoff{DestroysCreatureOrPlaneswalker}`, and the switch prices
the activation at the best creature to give up for it and answers the
"you may sacrifice" prompt it asks as it resolves. The first arena run
showed why both halves are needed: with the activation priced alone, the
−2 was taken and its prompt then scored "unrecognised choice", so "choose
nothing" won and the loyalty was spent for nothing.

Jace, the Mind Sculptor's 0 also declares the one card it nets
(`Draws: 1`); that is a catalog declaration both policies read.

Decks from the `work/s82-cards` dump with its `reversible_card` printings
flattened, lockstep, rotation, `--block-grace 0`, turn budget 60, Wilson
95% intervals, no stalls, develop `fcce33b6a` plus this change. The
head-to-head tables are the dsc precon table, mixed M5
(`dsc-death-toll, mardu-vampires, dimir-ninjas, azorius-counters`) and two
tables with atraxa-superfriends (`otc-grand-larceny, mono-white-weenie,
orzhov-aristocrats, atraxa-superfriends` and `m3c-graveyard-overdrive,
gruul-counters, mono-black-aristocrats, atraxa-superfriends`), each deal
played twice with the policies' seats swapped.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-norowsacpayoffs`, the four tables | 113000–113011, 113100–113111, 113200–113211, 113300–113311 | 96 | 48 / 48, 50.0% (40.2–59.8) | 0 / 0, 48 split |
| Grist's −2 in those games | | | taken 15 times in 8 games, each time sacrificing an Insect token or a Zulaport Cutthroat and destroying the reflexive pick (the switch off: never) | |
| `boteval strength` against the pin, the six precon tables, this change | 113500–113503 | 48 | 32 / 16, 66.7% (52.5–78.3), Elo +120 | 8 / 0, 16 mirror |
| the same deals, the switch off | 113500–113503 | 48 | 33 / 15, 68.8% (54.7–80.1), Elo +137; 47 of 48 games the same winner and turn | 9 / 0, 15 mirror |
| strength suite | | 1040 positions | 926 both ways, no new miss | |

The one game that differs (the m3c table, seed 113503 swapped) holds
neither Grist nor Jace; replayed alone it is the same game both ways, and
neither loaded run's, so it is timing under load. The games cannot tell
the change from noise; it is kept for the clearly wrong price and the
declined prompt it removes (`TestGristSacrificesAnInsectToDestroy`,
`TestGristPromptSacrificesTheInsect`).
