# Inspiring Call declares its counted draw (#7839)

From bot63's audit of token boards, anthems, pump effects and sacrifice
outlets (round 11).

**What changed.** Inspiring Call ("Draw a card for each creature you control
with a +1/+1 counter on it. Those creatures gain indestructible until end of
turn.") now declares #6655's `DrawsCounted: creatures_with_plus_one_counter`
beside its `survive | pump` answers. `drawnCards` (`draw_value.go`) already
counts that fact for Armorcraft Judge, so the cast is priced by the cards it
draws on this board. This is a catalog change only, with no switch.

**The audit.** 32 all-heuristic four-seat games on develop `f3af525c1`
(roll-up 66), lockstep, rotated, `--block-grace 0`, turn budget 40,
`GOMAXPROCS=1`, decision log `all` (the tables are listed in
`7837-a-source-counter-skips-a-sacrificed-source.md`). The selesnya-tokens
seat cast Inspiring Call in its own precombat main with no countered creature,
at the flat cast-spell +0.60, in seed 796300300 turn 9 and seed 796300304
turn 6. In seed 796300302 turn 7 it was cast ahead of a hold-up plan the same way.

**Same deals, develop against the branch**, on `blc-animated-army,
lcc-blood-rites, selesnya-tokens, m3c-creative-energy`, seeds 796300300–307:

| | games | Inspiring Call cast with no countered creature | same winner as develop |
|---|---:|---:|---:|
| develop `f3af525c1` | 8 | 3 | — |
| branch | 8 | 0 | 8 / 8 |

The card is one card in one deck, so the fix removes a wasted card rather than winning games.

**Against the pin** (`boteval strength --seeds 4`, curated): 19 / 24, 79.2%
(59.5–90.8%), Elo +232, pairs 9 same (current 8, baseline 1) / 3 split. That
is identical to develop `f3af525c1`, and all 24 games have the same winner on
the same turn. The suite is 2365 / 2754 on both, with no new miss.

Decks come from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened.
