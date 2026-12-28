# Stunned emerge fodder and Koma's tap bullet (judged118)

Two heuristic fixes from judged118's games with the Nauctis preview deck
(`preview-nauctis-sea-monsters`, led by Xeketh, Revenist Faithful) at four-seat
tables against precons, round 11 of #3615, section A.

| issue | switch | file | what changes |
|---|---|---|---|
| #9595 | `Config.SacrificeReadsStun` | `sacrifice_stunned.go` | A sacrifice takes off the share of the body that its stun counters idle: one untap in four for each counter, at most all of it (CR 122.1d). What its rows do stays in the price. |
| #9596 | `Config.TapPicksReadChosenMode` | `tap_mode.go`, `koma_cosmos_serpent.go` | Koma's tap bullet declares `ForTargets(TapsTarget(0))`, the purpose #7627 reads on a row that only taps. The heuristic now reads the purpose of the bullet a move chose, not only the row's, so the pick is priced by what the tap stops. The bullet's lock on activated abilities stays undeclared and unpriced, which errs toward using Koma less. No card text is read: docsguard's `TestCardTextRegexesOnlyFall` holds that. |

Both are on in `DefaultConfig` and off in `BaselineConfig`.

## The games

There were 16 all-heuristic games on develop `9ba6824bd`, using `--rotate --lockstep --block-grace 0 --turn-budget 40 --oracle-text --pressure` and `GOMAXPROCS=1`. The decision log was `all`. Cards came from the `work/s82-cards` dump, with 35 `reversible_card` printings flattened, art-series rows dropped, and Xeketh and The Noble Serpent named by oracle ID, because the dump predates their renames. The arena has no Casual option. It seats a preview deck at a plain table, because only the lobby refuses one.

| table | decks | seeds |
|---|---|---|
| N1 | nauctis, blc-animated-army, otc-quick-draw, m3c-graveyard-overdrive | 11800100–103 |
| N2 | nauctis, lcc-ahoy-mateys, mkc-blame-game, dsc-jump-scare | 11800200–203 |
| N3 | nauctis, m3c-creative-energy, lcc-blood-rites, blc-family-matters | 11800300–303 |
| N4 | nauctis, otc-most-wanted, mkc-revenant-recon, dsc-endless-punishment | 11800400–403 |

Every game ended, with 0 stalls, 0 rejected moves and 0 fallbacks. The preview deck won **2 of 16** (11800203 and 11800303).

## The windows

| position | seed, turn | develop chose | why it is wrong |
|---|---|---|---|
| `judged-6b9dcbda-646-s1` | 11800301 T5 | Tromokratis emerged off Xeketh (+4.79), over the same cast off The Watcher in the Water (−4.61) | The Watcher had nine stun counters and saves 5 mana instead of Xeketh's 4. Xeketh is the commander that grants emerge, and its loot fires only while it stays. |
| `judged-93189b6f-2090-s1` | 11800201 T9 | The Noble Serpent sacrificed to Koma to tap Giggling Skitterspike (+2.23) | The Skitterspike was already tapped and couldn't block, so the tap stopped nothing. The Serpent is an eight-mana 7/9. |
| `judged-93189b6f-2157-s1` | 11800201 T9 | The Noble Serpent sacrificed to Koma to tap Skysovereign for a turn (+1.59) | It gave up an eight-mana 7/9 for one turn's tap. |

The two Koma positions were captured before the bullet declared its purpose. Their frozen views were given the purpose the wire now sends for that bullet, `{"targets":[{"slot":0,"taps":"tap"}]}`, and nothing else was changed.

Two other Koma sacrifices of The Noble Serpent were right, so they are not positions. At seed 11800203 seq 2038, Lamentation's destroy trigger on the stack was taking it. At seq 2469, a second The Noble Serpent was on the stack and the legend rule was about to take one of them.

## Measured

- **Replays of the 16 games with both switches:** 9 are identical (same winner on the same turn). The preview deck won **3 of 16**, against 2. Seed 11800201 is the Koma game, and it turns into a preview-deck win.
- **Head to head** against `heuristic-without:SacrificeReadsStun+TapPicksReadChosenMode`. Two seats each played the four Nauctis tables, rotated, 8 games a table (seeds 11810100–107, 11810200–207, 11810300–307 and 11810400–407), and then again with the seats mirrored on the same seeds. The result is **32 / 64 decided, 50.0% (38.1–61.9%)**. Pairs: 0 won by the new policy in both seatings, 0 won by the old, 32 split. Every deal went to the same chair both ways, so it was the deal and not the switch that decided it. The numbers are from the final code, and an earlier build that read the bullet's text gave the same 32 / 64.
- **`boteval strength --seeds 4` against the pin `7f9090ce8b6f`:** the **same 24 games as develop** (14 / 24, 58.3%, Elo +58).
- **Suite:** 2779 / 2968, against develop's 2776 / 2968 on the same positions. The difference is the three positions above. There are 0 new misses.

## Filed and not fixed

- #9597 (tier 3): Xeketh's "draw two, then discard" declares no purpose. No emerge cast is credited with it, and nothing charges for losing it when Xeketh is the fodder: 4 of the 10 emerge casts sacrificed Xeketh. A declaration needs an "if it emerged" condition that every `creature_enters` reader respects.
- #9598 (tier 1): a sacrifice alternative cost's move label says "exiling" (emerge, Dread Return's flashback). Fixing it rewrites the label inside `judged-6b9dcbda-646-s1`.

## Games tally

judged118's 35 `games-tally/` CSVs cover **248 games**:

- the 16 judged games;
- 3 × 16 replays, one for each build;
- 2 × 64 head-to-head games, the first build and the final one;
- 2 × 24 strength games.

Another 35 games add no line. Develop's 24-game strength baseline and a 1-game smoke run were `--no-tally`. Three arena runs were killed for memory after 10 games between them, and a killed run writes no line; they were re-run in full.
