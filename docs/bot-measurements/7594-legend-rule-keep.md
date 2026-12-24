# The legend rule keeps the legend worth the most (#7594, S75)

**Change.** `Config.PriceLegendKeep` (`legend_keep.go`). The legend
rule's "keep one" prompt (CR 704.5j, kind `legend_rule`) had no reader,
so the first listed permanent stayed. Keeping one now costs the
`sacrificeLoss` of every other candidate (its board value whole, a card
over a token, its own dies trigger, a commander's recast), with a 0.05
tiebreak each for a kept copy that is untapped and one that can attack.
Off: `heuristic-without:PriceLegendKeep` and `BaselineConfig`.

**Found by** data55: 96 all-heuristic precon games on develop `a5a6f1cf6`,
seeds 7700000 + 100·t + g (t = 0–11, g = 0–7), lockstep, `GOMAXPROCS=1`,
decision logs. 12 legend-rule prompts, each answered by list order: an
Azlask token kept over Azlask the card (7701005 T9, 7700400 T11), a
tapped Omo over an untapped one with the same counters (7700906 T4).

All runs: four seats, `--rotate --lockstep --block-grace 0`, turn budget
60, `GOMAXPROCS=1` per game, decks from the `work/s82-cards` dump with its
`reversible_card` printings flattened. Wilson 95% intervals over decided
games.

| run | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-without:PriceLegendKeep`, both seatings, data55's tables 4 (`blc-peace-offering, m3c-eldrazi-incursion, otc-most-wanted, dsc-miracle-worker`), 9 (`blc-peace-offering, mkc-deadly-disguise, m3c-tricky-terrain, dsc-miracle-worker`) and 10 (`lcc-ahoy-mateys, otc-grand-larceny, blc-family-matters, m3c-eldrazi-incursion`) | 7703000 + 100·t + 0…15 | 96 | 49 / 47, 51.0% (41.2–60.8), Elo +7; pairs 1 / 0 / 47 |
| `boteval strength --seeds 8` against the pin (curated) | 1000–1007 | 48 | develop and the branch identical: 25 / 48, 52.1% (38.3–65.5), Elo +14, pairs 5 / 4 / 15, all 48 the same winner on the same turn |

**The decision.** The switch-on seats priced 8 legend-rule keeps in the
head to head and 6 differed from the first listed: Azlask the card over
its token, the untapped commander Omo over a tapped copy, The Master of
Keys with two everything counters over its summoning-sick token, and a
14/17 Ms. Bumbleflower token over a 7/11 one.

**Strength suite:** 2092 / 2549 on develop and the branch (pin 767), no
new miss.

**Kept** because it removes a clearly wrong answer with no regression in
games or the suite. The window is rare (8 keeps in 96 games), so the games
cannot show a win-rate effect.
