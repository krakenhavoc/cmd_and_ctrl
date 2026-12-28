# Turn-face-up timing: measurements (#9111)

`Config.FaceUpWaitsForMain` and `Config.LeftoverFaceUp`
([bot/9111-turn-face-up-timing.md](../bot/9111-turn-face-up-timing.md)).
Measured on develop `c0f503768` plus this change, by bot250 (round 11, A).

## The audit that found it

There were 20 all-heuristic four-seat precon games, with `--rotate --lockstep
--block-grace 0 --oracle-text`, decision log `all` and `GOMAXPROCS=1`. Decks came
from the `work/s82-cards` dump with its 35 `reversible_card` printings flattened.

| table | decks | seeds |
|---|---|---|
| t1 | lcc-blood-rites, m3c-eldrazi-incursion, otc-quick-draw, blc-animated-army | 25000100–103 |
| t2 | dsc-death-toll, mkc-deep-clue-sea, lcc-veloci-ramp-tor, m3c-creative-energy | 25000200–203 |
| t3 | otc-most-wanted, blc-peace-offering, dsc-jump-scare, mkc-revenant-recon | 25000300–303 |
| t4 | dsc-jump-scare, mkc-deadly-disguise, otc-quick-draw, lcc-blood-rites | 25000400–403 |
| t5 | mkc-deadly-disguise, dsc-jump-scare, blc-animated-army, m3c-eldrazi-incursion | 25000500–503 |

How often the turn-face-up special action was offered and taken, by window:

| window | offered | taken |
|---|---:|---:|
| the bot's own upkeep | 43 | 19 |
| the bot's own precombat main | 97 | 10 |
| the end step before the bot's turn | 9 | 0 |
| the bot's own draw step | 19 | 0 |
| everywhere else | 46 | 1 |

Of the 9 end-step offers, 2 had an empty stack: Ainok Survivalist and Body of
Knowledge in game `a8c43166` (seed 25000300), round 13. They're the strength-suite
position `face-up-timing-a8c43166-2690-s2`. The upkeep position is
`face-up-timing-04e9468f-1683-s1` (seed 25000500, round 10): Titania and then
Yedora, before the draw and the land drop.

## Head to head

Two chairs with both switches against two chairs of
`heuristic-without:FaceUpWaitsForMain+LeftoverFaceUp`, on two tables with the
morph and manifest decks. Decks follow the contestant, so each table was played a
second time with the contestants' chairs swapped, on the same seeds. Every deal
was played once with the morph decks on each side. Settings were lockstep,
`--rotate`, `--block-grace 0` and `GOMAXPROCS=1`.

| table | seeds | games | switches-on wins | share | Wilson 95% | deal pairs on / off / split |
|---|---|---:|---:|---:|---|---|
| dsc-jump-scare, mkc-deadly-disguise, otc-quick-draw, lcc-blood-rites | 91110000–023 | 48 | 25 | 52.1% | 38.3–65.5% | 2 / 1 / 21 |
| mkc-deadly-disguise, dsc-jump-scare, blc-animated-army, m3c-eldrazi-incursion | 91110100–123 | 48 | 24 | 50.0% | 36.4–63.6% | 3 / 3 / 18 |
| **total** | | **96** | **49** | **51.0%** | **41.2–60.8%** | **5 / 4 / 39** |

The morph decks won about as often with the switches as without: dsc-jump-scare
19 with and 19 without, mkc-deadly-disguise 9 with and 8 without. Every game was
decided, with 0 stalls. The result is within noise, and the change removes two
clearly wrong timings without a regression.

## Against the pin

`boteval strength --tables curated --seeds 4`, against the pin `7f9090ce8b6f`:

| build | wins of 24 | share | 95% CI | Elo |
|---|---:|---:|---|---|
| develop `c0f503768` | 14 | 58.3% | 38.8–75.5% | +58 (−79 to +196) |
| this change | 14 | 58.3% | 38.8–75.5% | +58 (−79 to +196) |

Both builds won the same 24 games, at the same turns. The curated tables hold no
morph decks. The dump used here names each flattened `reversible_card` printing
by its face (Anointed Procession, which `mono-white-weenie` plays, is one), so
the score is not comparable with runs on a dump flattened another way.

The suite is 2770 of 2961 (judged 2362 of 2553), with 0 new misses. It includes
the two new positions, which develop misses.
