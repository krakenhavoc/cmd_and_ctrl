# A source counter is worth nothing when the move sacrifices the source (#7837)

From bot63's audit of token boards, anthems, pump effects and sacrifice
outlets (round 11).

**What changed.** A "put a +1/+1 counter on this creature" row whose cost
sacrifices "a creature" may name its own source. With
`Config.SourceCounterSkipsSacrificedSource` (`sacrificed_source_counter.go`,
one hook where `moves.go` reads `sourceCounterValue`), the counter is
priced at nothing when the move's `sacrifice_ids` names the source. The
sacrifice and the death triggers it sets off are priced as before, so a
Carrion Feeder about to die to removal is still sacrificed in response.

**The audit.** 32 all-heuristic four-seat games on develop `f3af525c1`
(roll-up 66), lockstep, rotated, `--block-grace 0`, turn budget 40,
`GOMAXPROCS=1`, decision log `all`. The tables were `selesnya-tokens,
orzhov-aristocrats, mono-white-weenie, mono-black-aristocrats` (seeds
796300100–107), `selesnya-tokens, blc-squirreled-away, lcc-ahoy-mateys,
mardu-vampires` (796300200–207), `blc-animated-army, lcc-blood-rites,
selesnya-tokens, m3c-creative-energy` (796300300–307) and
`blc-family-matters, orzhov-aristocrats, otc-most-wanted, selesnya-tokens`
(796300400–407). Carrion Feeder sacrificed itself for its own counter in its
own main phase, on an empty stack, twice: seed 796300100 turn 5 (+0.57, over
sacrificing Blood Artist at +0.40) and seed 796300103 turn 3 (+0.41).

**Head to head** against `heuristic-without:SourceCounterSkipsSacrificedSource`,
two seats each, both seatings (`on,off,on,off` and `off,on,off,on`), lockstep,
rotated, on `orzhov-aristocrats, mono-black-aristocrats, golgari-reanimator,
selesnya-tokens` (all three non-token decks hold Carrion Feeder), seeds
7837100–115:

| seating | games | switch on won | share | 95% CI |
|---|---:|---:|---:|---|
| on, off, on, off | 16 | 8 | 50.0% | — |
| off, on, off, on | 16 | 9 | 56.3% | — |
| **all** | 32 | 17 | 53.1% | 36.4–69.1% |

One deal was won by the switch-on seats in both seatings, none by the
switch-off seats, and 15 were split. Feeder sacrificed itself for its counter
on an empty stack 6 times with the switch off and never with it on. The
switch-on seats sacrificed Feeder 4 times, all of them in response to removal
or a wipe (Living Death, Swords to Plowshares, Kindred Dominance, a lost
block), where it was dying anyway. Feeder is one card in three of the decks:
the fix removes a clearly wrong play rather than winning games.

**Against the pin** (`boteval strength --seeds 4`, curated): 19 / 24, 79.2%
(59.5–90.8%), Elo +232, pairs 9 same (current 8, baseline 1) / 3 split. That
is identical to develop `f3af525c1`, and all 24 games have the same winner on
the same turn. The suite is 2365 / 2754 on both, with no new miss.

Decks come from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened.
