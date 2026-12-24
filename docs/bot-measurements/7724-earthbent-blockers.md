# An earthbent land that dies in a block comes back (#7724, S75)

**Change.** `Config.BlockEarthbendReturns` (`block_earthbend.go`). An earthbent
land returns to the battlefield tapped when it dies, but the return was on the
wire only as a delayed trigger's label, so `blockerLoss` charged an earthbent
Smoldering Marsh as a land card lost. In `judged-2b0cd995-1635-s1`, at 12 life,
develop chumps Teysa Karlov with Delighted Halfling (2.10) over the Marsh
(0.60). The server now marks the return (`delayed_triggers[].returns`
`"battlefield_tapped"`, additive, [protocol.md](../protocol.md)), and Bristly
Bill (new `landfall_payoff.target_counters` 1) and Druid Class (`life_gain` 1)
declare their landfall rows. With the switch on, a blocker the bot owns that
such a return names is charged its body (its counters) less one land's
landfall (`landfallPayoff`), and is not a card traded (`cardTradeCost`); the
Marsh scores 2.17 and blocks. A landfall row's `target_counters` is priced as
counters on its source are. Off: `heuristic-without:BlockEarthbendReturns` and
`BaselineConfig`.

The frozen view predates the fields, so the window stays a known miss.
`TestEarthbentBlockerOnItsWindow` (`aiseat/suite`) stamps the three fields on a
copy: today's heuristic blocks with the Marsh, and with the switch off it does
not.

All runs: four seats, lockstep, rotated, both seatings of every deal, turn
budget 60, decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened. Wilson 95% intervals over decided games. Pairs are
current won both / baseline won both / split. The first three runs are on
develop `8a3b27767`, the gruul-counters run on `4e230ca0a`, where the branch
now sits.

| run | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-without:BlockEarthbendReturns`, wide tables (jund-landfall holds Bill, Druid Class and Earthbender Ascension) | 7724000–7724007 | 32 | 16 / 32, 50.0% (33.6–66.4), Elo +0; pairs 0 / 0 / 16 split |
| head to head, curated tables | 7724100–7724107 | 48 | 24 / 48, 50.0% (36.4–63.6), Elo +0; pairs 0 / 0 / 24 split |
| `boteval strength --seeds 8` against the pin (curated) | 1000–1007 | 48 | 31 / 48, 64.6% (50.4–76.6), Elo +104; pairs 11 / 4 / 9; develop `8a3b27767` 32 / 48 (12 / 4 / 8) |
| head to head, the curated table with gruul-counters (Bristly Bill) only | 7724200–7724215 | 32 | 16 / 32, 50.0% (33.6–66.4), Elo +0; pairs 0 / 0 / 16 split |

Against the pin, four games on the gruul-counters table changed (Bill's
landfall is now priced); one, seed 1006 swapped, went from a current win to
a baseline win. The 32-game head to head on that table, 16 more deals, split
every one, so that game is within noise.

**Strength suite:** 2354 / 2751, the same as develop `4e230ca0a`, no new miss
(the window stays known, see above).

**Tests.** `block_earthbend_test.go`: at 2 life, the Marsh chumps with the
return on the view and the Halfling with the switch off; without the return
the Halfling chumps (the guard).

**Kept** because it removes a clearly wrong chump choice with no regression in
the head to heads or the suite.
