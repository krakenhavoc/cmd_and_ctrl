# #3615 strength36: develop after roll-up 140 against roll-up 138

Measurement only: no code changes. Develop at `9962d85ba` (roll-up 140, #9727,
merged 2026-12-28 09:40Z) is measured against develop at roll-up 138
(`8a659e1f4`, #9619, merged 06:00Z), with the heuristic pinned at roll-up 138.
The span is roll-ups 139 (#9657) and 140 (#9727) and every PR merged straight
to develop between and around them, 35 commits in all. Twelve touch the bot seat
(`aiseat/`): #9658, #9661, #9639, #9667, #9701, #9699, #9683, #9720, #9731,
#9735, roll-up 139 and roll-up 140. Run on 2026-12-28 UTC, 10:36–12:16.

**Result: no regression.** Four-seat games are 293 / 283, which is +6 Elo
(−22 to +34). Heads-up is 186 / 198, −11 Elo (−46 to +24). Both intervals cover
50%. The suite is +8 with 0 new misses. The pile-on at the seat with the fewest
blockers did not move. There were no stalls, no draws and no crashes.

## Old Stickfingers

#9642 (merged in this span) stops Old Stickfingers' CDA reading its own power,
so develop needed no patch, and the strength and heads-up games ran on
develop's engine with both seats. Roll-up 138 doesn't have that fix, so its
pressure checkout carried the same one-line local change strength35 used
(`effects.CreatureCardsInGraveyard`, reads no power), not committed. It changes
no count.

## Four-seat (multiplayer): six precon tables, 576 games

`boteval strength --tables precon --no-suite --parallel 1 --seeds 12` ran as four
processes at `--seed` 790736, 790748, 790760 and 790772. That gives fresh deals
790736–790783 at every table (strength35 used 790688–790735), each one played in
both seatings. Every process had `GOMAXPROCS=1` and `GOMEMLIMIT=3000MiB`. There
were 0 stalls and 0 draws. The mean winning turn was 12.1 for develop and 12.4
for RU138.

| deals | develop / RU138 | share (Wilson 95%) | Elo (95%) | pairs (develop both / RU138 both / split) |
|---|---|---|---|---|
| 790736–790747 | 73 / 71 | 50.7% (42.6–58.7) | +5 (−52 to +61) | 5 / 4 / 63 |
| 790748–790759 | 75 / 69 | 52.1% (44.0–60.1) | +14 (−42 to +71) | 5 / 2 / 65 |
| 790760–790771 | 73 / 71 | 50.7% (42.6–58.7) | +5 (−52 to +61) | 4 / 3 / 65 |
| 790772–790783 | 72 / 72 | 50.0% (41.9–58.1) | 0 (−56 to +56) | 2 / 2 / 68 |
| **all** | **293 / 283** | **50.9% (46.8–54.9)** | **+6 (−22 to +34)** | 16 / 11 / 261 |

By table, 96 games each. No table is significant.

| table | develop / RU138 | share (Wilson 95%) | Elo (95%) |
|---|---|---|---|
| BLC | 47 / 49 | 49.0% (39.2–58.8) | −7 (−76 to +62) |
| LCC | 49 / 47 | 51.0% (41.2–60.8) | +7 (−62 to +76) |
| MKC | 49 / 47 | 51.0% (41.2–60.8) | +7 (−62 to +76) |
| OTC | 48 / 48 | 50.0% (40.2–59.8) | 0 (−69 to +69) |
| DSC | 47 / 49 | 49.0% (39.2–58.8) | −7 (−76 to +62) |
| M3C | 53 / 43 | 55.2% (45.3–64.8) | +36 (−33 to +106) |

261 of 288 deals split by seat order. 27 went to one build in both seatings:
- Develop (16): BLC 790771; LCC 790740; MKC 790746, 790748, 790760; OTC 790746; DSC 790742, 790757, 790758, 790760, 790773; M3C 790746, 790751, 790757, 790763, 790774.
- RU138 (11): BLC 790747, 790765; MKC 790745, 790783; OTC 790783; DSC 790740, 790743, 790750, 790755, 790761, 790765.

That is fewer one-sided deals than strength35's 46, though this span also
holds two roll-ups. They lean to develop, 16 to 11. DSC is evenly split, 5 to 6.

## Heads-up: 384 games

This is strength23–35's setup with the same deals:
- `boteval arena --seats heuristic,heuristic-pinned`, then the same with the seats swapped.
- Six two-deck lineups: `blc-animated-army`/`blc-family-matters`, `lcc-blood-rites`/`lcc-explorers-of-the-deep`, `mkc-blame-game`/`mkc-deep-clue-sea`, `otc-most-wanted`/`otc-desert-bloom`, `dsc-endless-punishment`/`dsc-miracle-worker` and `m3c-tricky-terrain`/`m3c-graveyard-overdrive`.
- Deals 788000 + 100·lineup + 0–31, lockstep, 40 life, turn budget 60, `--block-grace 0`, `GOMAXPROCS=1`.

Every game was decided. The mean winning turn was 10.2 for both builds.

| lineup | develop / RU138 | share (Wilson 95%) | Elo (95%) | pairs (develop both / RU138 both / split) |
|---|---|---|---|---|
| BLC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| LCC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| MKC | 30 / 34 | 46.9% (35.2–58.9) | −22 (−106 to +63) | 0 / 2 / 30 |
| OTC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| DSC | 28 / 36 | 43.8% (32.3–55.9) | −44 (−129 to +41) | 0 / 4 / 28 |
| M3C | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| **all** | **186 / 198** | **48.4% (43.5–53.4)** | **−11 (−46 to +24)** | 0 / 6 / 186 |

186 of 192 deals split by seat order. The six one-sided deals all went to RU138:
MKC 788217 and 788219, and DSC 788404, 788405, 788414 and 788431. Six to none
is a two-sided sign-test p of about 0.03 on its own, but the four-seat
one-sided deals lean the other way (16 to 11), and taken together the
one-sided deals are 16 to 17. No lineup and no total is significant, so
nothing is filed. The DSC heads-up lineup is the one to watch in strength37:
strength35 had one DSC deal one-sided to develop (788405), and here that deal
went to RU138.

## The suite

`boteval strength --no-games` on `9962d85ba` against the RU138 pin: **2794 / 2983**,
against the pin's 2786 (+8), with **0 new misses**. Targeting is 115 against 111,
judged is 2380 against 2377, and choice is 88 against 87. Combat 97, mana 74 and
multiplayer 40 are equal. 189 misses are known, against strength35's 188. The
pin passes one of them, `judged-16bc5ac0-1606-s0`, which is already listed.

## Pile-on pressure (#7943, #8030)

This is focus1's `boteval arena --pressure` setup, unchanged:
- Four seats, lockstep, `--rotate`, `--block-grace 0`, turn budget 40, 40 life, `GOMAXPROCS=1`.
- Three lineups × four deck shifts × four rotated games, which is 48 games a split, on seeds `8030000 + 100·lineup + 10·shift + game`.
- The lineups are focus1's L0–L2 from #8030. Shift `s` seats deck `(k+s) mod 4` of the lineup in contestant `k`'s place. L0 includes `dsc-death-toll`, so RU138 ran with the local patch above.
- The watched seat is contestant 0: the heuristic in split A, and `random`, the seat with the fewest blockers, in split B. Under `--rotate` it sits at position `game mod 4`.

Both builds ran here, RU138 from its own checkout. All 192 games ended normally,
with no stalls. The excess uses strength24–35's formula:
- Count each round that starts with all four seats alive (life above 0 at the round's first turn).
- A seat's loss is its life at the round's start minus its life at the next round's start, or its final life if there is no next round. The later life is clamped at 0, and so is the loss.
- The excess is the watched seat's loss minus the mean of the other three, with a 95% normal interval over rounds.

Dogpiles (three or more seats attacking, all at one seat, in a four-alive round)
come from `boteval pressure --watch 0`.

The RU138 rows reproduce strength35's develop rows (the same commit and the
same patch) in every column, so the two builds compare directly.

| split | build | four-alive rounds | excess on watched, life/round (95%) | life lost watched / other | dogpile rounds (on watched) |
|---|---|---|---|---|---|
| A heuristic | RU138 → develop | 397 → 396 | −0.27 ± 0.48 → −0.31 ± 0.46 | 2.62/2.89 → 2.56/2.87 | 2/137 (0) → 2/140 (0) |
| **B random (fewest blockers)** | RU138 → develop | 365 → 366 | **+2.00 ± 0.65 → +2.00 ± 0.64** | 4.17/2.17 → 4.19/2.19 (1.92× → 1.91×) | **3/105 (3) → 3/104 (3)** |

Between the builds, 36 of the 48 split-B games were identical (same winner, turn
and final life), and 45 had the same winner. In split A the counts were 35 and 43.
That is more identical games than strength35's 21 and 19. **Roll-ups 139 and 140
left the pile-on unchanged.** The weak seat still loses about 1.9× an average
seat's life each round, and it still takes the same three dogpiles.

## Games tally

Every run wrote its own lines under [`games-tally/`](games-tally/): 576
strength games, 384 heads-up arena games and 192 pressure games (96 on each
build). That is 1,152 games in all. The RU138 pressure lines carry the revision
`8a659e1f4cdc`, because that checkout was detached.

## Method

- `scripts/pin-heuristic.sh 8a659e1f4` ran in the checkout of `9962d85ba`. It compiled unchanged and was not committed.
- The Old Stickfingers patch (above) was local in the RU138 checkout only and was not committed.
- Decks came from the `work/s82-cards` dump, with its 35 `reversible_card` printings flattened to their front face. All six tables loaded on both builds.
- The box has 4 cores and 15 GB. Strength ran first, four processes at once. Then heads-up and pressure ran four at a time, and the suite ran last.

## Reading with strength16–35

Measured four-seat Elo for each span:
- strength16: +14
- strength17: +19
- strength18: −3
- strength19: +5
- strength20: −2
- strength21: −4
- strength22 (95–102 against 94): +10
- strength23 (103–105 against 102): +11
- strength24 (106–110 against 105): −4
- strength25 (111–114 against 110): −11
- strength26 (115–118 against 114): −2
- strength27 (119–123 against 118): +4
- strength28 (124–126 against 123): +5, heads-up 0
- strength29 (124–128 against 123): +16, heads-up −7
- strength30 (129–130 against 128): −2, heads-up 0
- strength31 (131–133 and seven PRs, against 130): 0, heads-up −4
- strength32 (134 and the PRs after it, against 133): +5, heads-up +5
- strength33 (134–135 and the PRs around them, against 133): +8, heads-up +7
- strength34 (136 and the PRs around it, against 135): +2, heads-up 0
- strength35 (137–138 and the PRs around them, against 136): +12, heads-up +4
- **strength36 (139–140 and the PRs around them, against 138): +6 (−22 to +34), heads-up −11 (−46 to +24)**
