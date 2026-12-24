# Early casts: idle enters effects, counted Treasures, ramp before minor plays (#6655, S75)

Three switches, on in `DefaultConfig` and off in `BaselineConfig`, and one
card declaration:

| change | positions that now pass |
|---|---|
| `Config.ChargeIdleEnters` (`idle_enters.go`): an enters effect that does nothing yet is charged, and waits behind a mana rock | `judged-9ee8978a-780-s1` (Garruk's Uprising), `judged-2eb709a2-589-s1` (The Master of Keys at X=0) |
| `Config.PriceCountedTreasures` (`counted_treasures.go`): Treasures counted on the table | `judged-0a82d23b-266-s3` (Dockside Extortionist) |
| `Config.RampFirstMinor` (`ramp_first_minor.go`): ramp first on turns 2 and 3 also goes ahead of a crewless Vehicle and removal at a trinket, and cracking a Bauble is ramp | `judged-344461ff-435-s3` (Aethersphere Harvester) |
| Mass Mutiny declares each pick a threaten, priced by `Config.PriceThreatens` (#7025) | `judged-143c9467-610-s0` |

The suite is 2175 of 2635 (base `2dbb523405`: 2170, pin 787), nothing lost.
The frozen views of the Dockside, Uprising and Mass Mutiny positions were
stamped with the new declaration on that one card and nothing else.
As a check, all 54 positions with one of these cards in a visible hand were run
with every such copy declared: no position that passed was lost.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-without:ChargeIdleEnters`, two precon tables | 6655100–6655107 | 32 | 16 / 32, 50.0% (33.6–66.4), Elo +0; all 16 pairs split |
| head to head against `heuristic-without:RampFirstMinor`, the same tables | 6655200–6655207 | 32 | 16 / 32, 50.0% (33.6–66.4), Elo +0; all 16 pairs split |
| `boteval strength --seeds 4` against the pin, base `2dbb523405` then this branch | 6655300–6655303 | 24 | 11 / 24 on both, 45.8% (27.9–64.9), Elo −29; all 24 games the same winner on the same turn |

The `RampFirstMinor` run is on the final code. The other two were played before
three late fixes: a trinket has no triggered row, `smallCreature` reads power
alone, and `idleEntersCost` skips dies and exert triggers.

The tables are m3c-eldrazi-incursion, otc-quick-draw, dsc-miracle-worker,
m3c-creative-energy; and otc-desert-bloom, m3c-graveyard-overdrive,
dsc-jump-scare, lcc-veloci-ramp-tor. Between them they hold every card above
but Dockside Extortionist, which no arena deck plays, so
`PriceCountedTreasures` has no head to head and rests on its position and unit
tests. The games cannot tell the other two switches from noise. They are kept
because each removes a clearly wrong decision with no regression.

`smallCreature` (`ramp_first.go`) also stops adding +1/+1 counters to a power
that already includes them, which changes no position.

One window stays a known miss (#7711). `judged-1a87e343-417-s2` (Kolaghan's Command
at Ransom Note, a Clue): the Clue's spent enters trigger is on the wire as a
plain triggered row, so it reads as an engine and not a trinket. Two more
missed on their labels: `judged-b1ff2c1d-1616-s3` (Y'shtola costs eight
with her tax, not four) and `judged-9f161a02-159-s3` (Tannuk with no land in
hand, against ramp first). The owner now accepts the bot's play there as well as the judge's.
