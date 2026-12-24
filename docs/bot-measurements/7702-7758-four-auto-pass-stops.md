# Four auto-pass stops (#7702, #7751, #7758, #7759, S75)

What the four rules of ADR 0009's amendment of 2026-12-24 do to smart
auto-pass's stops. There is no config switch: the heuristic seats don't read
`answers_now`, so no bot decision changes, and every pair of runs below has
the same windows and the same bot actions.

`boteval arena --autopass`, four heuristic seats, `--lockstep --rotate
--block-grace 0`, `GOMAXPROCS=1`, on develop `a430b365a8` with and without the
change. "False stops" are stops outside the seat's own main phases where the
bot did nothing. "Missed" are passes where it acted.

## #7758 and #7751, on the seeds the issues name

Tables: T0 esper-control, atraxa-superfriends, mono-red-aggro, simic-ramp; T1
atraxa-superfriends, esper-control, selesnya-tokens, golgari-reanimator; T2
esper-control, izzet-spellslinger, atraxa-superfriends, mono-green-stompy; T3
atraxa-superfriends, azorius-counters, esper-control, boros-voltron. Six games
each, seed base + 100·t + g.

| seeds | windows | stops before | stops after | false stops | missed |
|---|---:|---:|---:|---:|---:|
| 7932000 (#7758) T0 | 11,094 | 1,517 | 1,445 | 440 → 368 | 9 → 9 |
| 7932000 (#7758) T1 | 18,602 | 2,571 | 2,555 | 730 → 715 | 24 → 25 |
| 7932000 (#7758) T2 | 16,186 | 2,214 | 2,215 | 543 → 544 | 14 → 14 |
| 7932000 (#7758) T3 | 15,816 | 2,481 | 2,431 | 736 → 686 | 27 → 27 |
| **7932000, 24 games** | 61,698 | **8,783** | **8,646** | 2,449 → 2,313 | 74 → 75 |
| **7930000 (#7751), 24 games** | 62,229 | **8,548** | **8,480** | 2,482 → 2,414 | 89 → 89 |

- Loran of the Third Path held 200 false stops on the first seeds and 1 after,
  86 and 1 on the second.
- The one new missed answer is a Loran draw the bot made in a window that now
  passes.
- With #7758 switched off, #7751 alone takes the second seeds from 8,548 stops
  to 8,552: 4 more in 24 games, all at an opponent's end step. Most of the end
  steps where Teferi, Master of Time's +1 now answers were stops already,
  through his −3 or another card.

## #7702

The issue's setup, on the four tables that hold most of its evidence (seeds
7860000 + 1000·t + g, g = 0–7, t = 0, 3, 4, 6). The arena doesn't give the
rules engine the card database's text, so a rule that reads card text keeps
every match there, and a plain run shows no change. Both binaries here were
built with `game.OracleRulesText` set from the dump, as the live server sets
it; that line isn't committed. All four rules are in the "after" side.

| table | windows | stops before | stops after | false stops |
|---|---:|---:|---:|---:|
| T0 selesnya-tokens, dimir-ninjas, azorius-counters, mono-green-stompy | 13,819 | 1,851 | 1,842 | 483 → 474 |
| T3 esper-control, orzhov-aristocrats, jund-landfall, wubrg-dragons | 20,932 | 3,273 | 3,256 | 1,062 → 1,045 |
| T4 boros-voltron, mono-white-weenie, dimir-ninjas, selesnya-tokens | 18,624 | 2,257 | 2,248 | 574 → 565 |
| T6 blc-animated-army, otc-most-wanted, mkc-deadly-disguise, dsc-death-toll | 13,675 | 1,514 | 1,512 | 259 → 257 |
| all, 32 games | 67,050 | 8,895 | 8,858 | 2,378 → 2,341 |

False stops held by the permanent-only rows: Heroic Intervention 18 → 8, Dawn's
Truce 9 → 5, Akroma's Will 15 → 11, Mother of Runes 7 → 3, Whisperwood Elemental
18 → 16. Missed answers stay at 54. T3's change is mostly Loran's.

## What the games can't show

No arena deck holds a card that opens another planeswalker's loyalty abilities,
so #7759 is tested only in `internal/legal`. No game here shows a stop #7758
takes from a real answer (Tormod's Crypt under a reanimation spell); the
amendment lists those rows.

## #7972: the real answers in #7758's class declare

Six more rows declare what they answer (ADR 0009's amendment lists them). No
arena deck holds one, so two scratch builds on develop `c5efa0d517`, with and
without the change, got copies in place of other cards: 6 Brigid, Hero of
Kinsbaile and 2 Thran Foundry in mono-white-weenie, 5 Gríma Wormtongue, 2
Brigid and 1 Thran Foundry in orzhov-aristocrats, 6 Keeper of the Beasts and 2
Thran Foundry in mono-green-stompy. A real deck holds one copy at most, so
these counts are high.

| table | windows | stops before | stops after | false stops | missed |
|---|---:|---:|---:|---:|---:|
| those three and golgari-reanimator, seeds 7972000–2 | 4,787 | 546 | 552 | 79 → 85 | 11 → 11 |
| orzhov-aristocrats, esper-control, mono-white-weenie, mono-red-aggro, seeds 7973000–7 | 15,779 | 2,118 | 2,122 | 609 → 613 | 26 → 26 |

- The added stops come in declare blockers, combat damage and end of combat,
  and under an opponent's spell.
- Seeds 7972003–7 were played too. The bots read `purpose.answers`, and game
  7972003 went another way (14 turns, then 18), so that table's 8 games don't
  compare: 1,548 → 1,638 stops, 41 of the false ones Brigid's.
- The bots activated Brigid in windows with no creature for her to hit (7
  times in the first table, on both sides). Those count as missed answers, and
  they aren't ones.
- Guiding Spirit and The Karst, Enchanted were in no deck. `internal/legal`
  checks only what they declare.
