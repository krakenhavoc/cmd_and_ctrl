# Populate rows, and haste after the declaration (#7150, S75)

Two judged windows. The rules are in [bot.md](../bot.md), under "Populate and
proliferate are riders too" and beside `PriceKeywordChoices`.

| switch | test that fails with it off | what must not change |
|---|---|---|
| `PopulateMakesNewToken` | `TestTrostaniPopulatesOnlyWhatIsWorthCopying`, `TestPopulatePriceIgnoresTheOriginalsCounters`, `TestPopulatePicksTheBestCopy` | a token worth copying is copied; `TestXavierSalChargesTheCounterHePaysWith` keeps a counter worth more than the copy |
| `HasteNeedsOpenAttack` | `TestHasteOnceAnAttackerIsDeclared` | haste is still bought before combat, and in the declare-attackers step with nothing declared |

Both positions stayed known misses until 2026-12-25, when the owner had the
first view refreshed and a pass accepted in the second
([record](7150-what-a-surveil-grows.md#the-positions-settled-2026-12-25)):

- `judged-4ae450d6-1318-s3` (Trostani, Selesnya's Voice): the frozen view
  predated the populate her row now declares. With it the bot populates; with
  `PricePopulateProliferate` off it does not (`TestRefreshedPositions7150`).
- `judged-877466f0-1575-s0` (Shifting Ceratops): two attackers are already
  declared, and the pass that would let the haste resolve ends the
  declaration (CR 508.1, #3621), so the accepted move spends {G} for nothing.
  `TestCmdr2B07CeratopsHasteAfterAnAttackerIsDeclaredIsTooLate` shows it in
  the engine.

The suite is 2503 of 2766 (pin 832) on develop `c5efa0d51`: 263 known
misses, no new one. The games below were played on develop `30cde900d`.

Head to head, `heuristic` against
`heuristic-without:PopulateMakesNewToken+PricePopulateProliferate+HasteNeedsOpenAttack`
(the third switch stands in for the undeclared rows), 8 deals × 2 seatings a
table, seeds 7150100–7150107:

| table | games | wins with | wins without | share (95% CI) |
|---|---:|---:|---:|---|
| selesnya-tokens, azorius-counters, golgari-reanimator, mardu-vampires | 16 | 7 | 9 | 43.8% (23.1–66.8) |
| selesnya-tokens, lcc-veloci-ramp-tor, mono-green-stompy, mono-red-aggro | 16 | 8 | 8 | 50.0% (28.0–72.0) |
| all | 32 | 15 | 17 | 46.9% (30.9–63.6) |

That is indistinguishable from noise.

Against the pin (`strength --seeds 8`, the nightly's three tables, 48
games) `heuristic` and the same binary with the three switches off each won
32 of 48, 66.7% (52.5–78.3%): no difference on decks without these cards.

In 8 four-heuristic games with the selesnya-tokens deck in one chair
(seeds 7150500–7150507) the bot activated Trostani's populate 17 times and
a copy of her row on Drana and Linvala once, each at a positive price.
