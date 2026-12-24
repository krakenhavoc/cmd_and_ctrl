# The cost reducer before the spell it discounts (#7614, S75)

The turn plan paid every spell at the price it costs now, so two spells that fit only after the first makes the second cheaper read as too dear. Measured on `483b0af0c` (develop `639a9ca08`, roll-up 57, plus two queued bot batches) plus the change, lockstep, rotation, turn budget 60.

`Config.PlanCostCuts` (`plan_cost_cuts.go`; off = `heuristic-without:PlanCostCuts`) tries such a set again with its reducers first. It reads two new declared facts: `ability_rows[i].discounts` on 18 reducers, and `purpose.affinity_for` on a spell with affinity for artifacts, creatures, enchantments or Equipment. Hedron Crab and Ruin Crab now declare their landfall row (`mills_others` 3), so `LandfallPayoffFirst` plays them before the land.

- `judged-84c081bf-405-s1` passes: Goreclaw, then Polukranos for {G}{G}, over Rampaging Baloths alone.
- `judged-87e2afac-759-s0` passes: Chief of the Foundry, then Thought Monitor for {U}.
- `judged-6bf7daaa-589-s1` passes: Hedron Crab before the land. This is the declaration, not the switch.
- `judged-ee4b6db0-520-s0` passes: #7379 fixed it, and its frozen view only lacked the row Zimone declares since then.

Six frozen views gained the fields the catalog now sends for their cards, and nothing else.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-without:PlanCostCuts`, three tables with the reducer and affinity decks (below) | 7614000–7614007 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0 (-97 to +97); pairs 1 / 1 / 22 split |
| strength suite | | 2639 positions | 2177, from 2173; no new miss |

The tables: mono-green-stompy and mono-blue-artifacts with izzet-spellslinger and lcc-veloci-ramp-tor; with m3c-creative-energy and mkc-revenant-recon; with lcc-explorers-of-the-deep and mkc-deep-clue-sea.

In those 48 games the bot chose 34 plans that only the discount pays for. In 25 of them the first cast was not the best single move, so the switch changed that window's choice. The games cannot tell the change from noise. It is kept because each such plan casts one more spell for the same mana.
