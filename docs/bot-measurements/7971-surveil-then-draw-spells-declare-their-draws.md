# Surveil-then-draw spells declare their draws (#7971, S75)

A catalog change with no switch. Six spells that surveil or scry and then
draw carry the draw on surveil's `ThenTail` (or after it), and declared
none of it. Preordain, the sibling, declares `Draws: 1, Scry: 2`.

| card | now declares |
|---|---|
| Opt | `Draws: 1`, `Scry: 1`, `value` |
| Consider | `Draws: 1`, `value` |
| Curate | `Draws: 1`, `value` |
| Notion Rain | `Draws: 2`, `DamagesController: 2`, `value` |
| Plan the Heist | `Draws: 3`, `value` |
| Hymn of the Faller | `Draws: 1`, `value` |

`TestSurveilThenDrawSpellsDeclareTheirDraws`
(`cards/effects/tests/p/surveil_draw_purposes_test.go`) pins them.

**The miss.** In #3615 judged64's 24 precon games Curate was offered 152
times and never cast, at +0.10 in all 149 priced offers. Notion Rain was
offered 29 times at +0.36 and never cast. With no draw declared,
`isEndStepDraw` doesn't treat Curate as a draw instant, so the bot never
keeps mana for it at the end step before its turn.

**Measured.** Develop `cf9e545bf` against the branch, all four seats
heuristic, the same seeded deals, rotation, lockstep, `--block-grace 0`,
turn budget 40, `GOMAXPROCS=1`. 16 games on each of two mkc tables:

| table (seeds) | binary | Curate cast / offered | Notion Rain cast / offered | same winner as develop |
|---|---|---|---|---|
| `dsc-jump-scare, m3c-tricky-terrain, lcc-explorers-of-the-deep, mkc-revenant-recon` (7971000–015) | develop | 0 / 26 | 1 / 12 | |
| | branch | 0 / 26 | 1 / 10 | 15 of 16 |
| `blc-squirreled-away, dsc-miracle-worker, mkc-deep-clue-sea, otc-desert-bloom` (7971100–115) | develop | 2 / 228 | — | |
| | branch | 3 / 170 | — | 16 of 16 |

The effect on these decks is small. Curate is a weak card beside the
precons' permanents, and the bot taps out in its main phase. The change
makes the catalog tell the truth about what these spells do, which Opt
and Consider in players' own decks need too.

**Strength.** `boteval strength --seeds 4` (curated, the `work/s82-cards` dump with its 35 `reversible_card` printings flattened) against the pin, on develop `cf9e545bf` and on the branch: identical, 16 / 24 (66.7%, 46.7–82.0), Elo +120, pairs 6 same (current 5) / 6 split.
