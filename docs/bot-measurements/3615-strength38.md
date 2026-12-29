# #3615 strength38: develop after roll-up 144 against roll-up 141

Measurement only: no code changes. Develop at `fbb733bd6` (roll-up 144, #9924,
merged 2026-12-28 15:51Z) is measured against develop at roll-up 141
(`2ba6b40b55`, #9750, merged 12:45Z), with the heuristic pinned at roll-up 141.
The span is roll-ups 142 (#9863), 143 (#9919) and 144 (#9924) and the PRs
merged straight to develop between them, 10 first-parent commits in all. Four
touch the bot seat (`aiseat/`): #9767 and the three roll-ups. Run on
2026-12-28 UTC, 16:33–19:10.

**Result: no regression.** Four-seat games are 286 / 290, −2 Elo (−31 to +26).
Heads-up is exactly even at 192 / 192, 0 Elo (−35 to +35). Both intervals cover
50%. The suite is +9 with 0 new misses. The pile-on at the seat with the fewest
blockers did not move outside its interval. There were no stalls, no draws and no
crashes.

## Four-seat (multiplayer): six precon tables, 576 games

`boteval strength --tables precon --no-suite --parallel 1 --seeds 12` ran as four
processes at `--seed` 790832, 790844, 790856 and 790868. That gives fresh deals
790832–790879 at every table (strength37 used 790784–790831), each one played in
both seatings. Every process had `GOMAXPROCS=1` and `GOMEMLIMIT=3000MiB`. There
were 0 stalls and 0 draws. The mean winning turn was 12.4 for develop and 12.3
for RU141.

| deals | develop / RU141 | share (Wilson 95%) | Elo (95%) | pairs (develop both / RU141 both / split) |
|---|---|---|---|---|
| 790832–790843 | 73 / 71 | 50.7% (42.6–58.7) | +5 (−52 to +61) | 2 / 1 / 69 |
| 790844–790855 | 68 / 76 | 47.2% (39.2–55.3) | −19 (−76 to +37) | 2 / 6 / 64 |
| 790856–790867 | 75 / 69 | 52.1% (44.0–60.1) | +14 (−42 to +71) | 4 / 1 / 67 |
| 790868–790879 | 70 / 74 | 48.6% (40.6–56.7) | −10 (−66 to +47) | 3 / 5 / 64 |
| **all** | **286 / 290** | **49.7% (45.6–53.7)** | **−2 (−31 to +26)** | 11 / 13 / 264 |

By table, 96 games each. No table is significant.

| table | develop / RU141 | share (Wilson 95%) | Elo (95%) | one-sided (develop / RU141) |
|---|---|---|---|---|
| BLC | 45 / 51 | 46.9% (37.2–56.8) | −22 (−91 to +47) | 0 / 3 |
| LCC | 46 / 50 | 47.9% (38.2–57.8) | −14 (−84 to +55) | 0 / 2 |
| MKC | 50 / 46 | 52.1% (42.2–61.8) | +14 (−55 to +84) | 3 / 1 |
| OTC | 48 / 48 | 50.0% (40.2–59.8) | 0 (−69 to +69) | 2 / 2 |
| DSC | 49 / 47 | 51.0% (41.2–60.8) | +7 (−62 to +76) | 3 / 2 |
| M3C | 48 / 48 | 50.0% (40.2–59.8) | 0 (−69 to +69) | 3 / 3 |

264 of 288 deals split by seat order. Twenty-four went to one build in both seatings:
- Develop (11): MKC 790844, 790856, 790864; OTC 790859, 790865; DSC 790836, 790871, 790876; M3C 790840, 790852, 790874.
- RU141 (13): BLC 790847, 790868, 790878; LCC 790846, 790862; MKC 790838; OTC 790849, 790879; DSC 790844, 790845; M3C 790853, 790873, 790876.

They split 11 to 13. BLC is 0 to 3, which is p = 0.25 on a two-sided sign
test, and BLC's share is inside its interval, so nothing is filed. It is the
table to watch in strength39.

## Heads-up: 384 games

This is strength23–37's setup with the same deals:
- `boteval arena --seats heuristic,heuristic-pinned`, then the same with the seats swapped.
- Six two-deck lineups: `blc-animated-army`/`blc-family-matters`, `lcc-blood-rites`/`lcc-explorers-of-the-deep`, `mkc-blame-game`/`mkc-deep-clue-sea`, `otc-most-wanted`/`otc-desert-bloom`, `dsc-endless-punishment`/`dsc-miracle-worker` and `m3c-tricky-terrain`/`m3c-graveyard-overdrive`.
- Deals 788000 + 100·lineup + 0–31, lockstep, 40 life, turn budget 60, `--block-grace 0`, `GOMAXPROCS=1`.

Every game was decided. The mean winning turn was 10.1 for both builds.

| lineup | develop / RU141 | share (Wilson 95%) | Elo (95%) | pairs (develop both / RU141 both / split) |
|---|---|---|---|---|
| BLC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| LCC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| MKC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 1 / 1 / 30 |
| OTC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| DSC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 1 / 1 / 30 |
| M3C | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| **all** | **192 / 192** | **50.0% (45.0–55.0)** | **0 (−35 to +35)** | 2 / 2 / 188 |

188 of 192 deals split by seat order. The one-sided deals are MKC 788218 and
DSC 788404 for develop, and MKC 788219 and DSC 788402 for RU141. The four DSC
deals strength36 and strength37 lost to their pins (788404, 788405, 788414,
788431) no longer go to the pin: the RU141 pin has `ScryKeepsByRank` and
`TopReadsMiracle` too, so three of them split and 788404 now goes to develop.

## The suite

`boteval strength --no-games` on `fbb733bd6` against the RU141 pin: **2804 / 2993**,
against the pin's 2795 (+9), with **0 new misses**. Combat is 98 against 97,
targeting 118 against 115, multiplayer 42 against 40, choice 88 against 87 and
judged 2384 against 2382. Mana 74 is equal. 189 misses are known, the same as
strength37. The pin passes none of them.

## Pile-on pressure (#7943, #8030)

This is focus1's `boteval arena --pressure` setup, unchanged:
- Four seats, lockstep, `--rotate`, `--block-grace 0`, turn budget 40, 40 life, `GOMAXPROCS=1`.
- Three lineups × four deck shifts × four rotated games, which is 48 games a split, on seeds `8030000 + 100·lineup + 10·shift + game`.
- The lineups are focus1's L0–L2 from #8030. Shift `s` seats deck `(k+s) mod 4` of the lineup in contestant `k`'s place.
- The watched seat is contestant 0: the heuristic in split A, and `random`, the seat with the fewest blockers, in split B. Under `--rotate` it sits at position `game mod 4`.

Both builds ran here, RU141 from its own checkout, with no patch. All 192 games
ended normally, with no stalls. The excess uses strength24–37's formula:
- Count each round that starts with all four seats alive (life above 0 at the round's first turn).
- A seat's loss is its life at the round's start minus its life at the next round's start, or its final life if there is no next round. The later life is clamped at 0, and so is the loss.
- The excess is the watched seat's loss minus the mean of the other three, with a 95% normal interval over rounds.

Dogpiles (three or more seats attacking, all at one seat, in a four-alive round)
come from `boteval pressure --watch 0`.

My RU141 split-B row reproduces strength37's develop row (`86e0720c4`, which is
roll-up 141 plus engine fixes) exactly: 367 rounds, +2.12 ± 0.65, 4.25/2.13,
dogpiles 3/102 (3).

| split | build | four-alive rounds | excess on watched, life/round (95%) | life lost watched / other | dogpile rounds (on watched) |
|---|---|---|---|---|---|
| A heuristic | RU141 → develop | 396 → 402 | −0.31 ± 0.46 → −0.29 ± 0.46 | 2.56/2.87 → 2.53/2.82 | 2/140 (0) → 2/143 (0) |
| **B random (fewest blockers)** | RU141 → develop | 367 → 366 | **+2.12 ± 0.65 → +2.19 ± 0.66** | 4.25/2.13 → 4.29/2.10 (1.99× → 2.05×) | **3/102 (3) → 3/99 (3)** |

Between the builds, 41 of the 48 split-B games were identical (same winner, turn
and final life), and 46 had the same winner. In split A it was 33 and 42.
**Roll-ups 142–144 left the pile-on within noise.** The weak seat still loses
about 2× an average seat's life each round, and it still takes the same three
dogpiles.

Games 8030202 and 8030212 (L2, `m3c-creative-energy`) have one rejected move on
both builds: Sphinx of the Revelation's `Pay X {E}` draw offered at an X the seat
couldn't pay. That is #9906, and the rejection stops `boteval pressure` reading
the file, which is #9905. Both are open and already filed, so nothing new is
filed. For the dogpile count I removed `runner.rejections` from a copy of every
file.

## Games tally

Every run wrote its own lines under [`games-tally/`](games-tally/), in 64 new files:
- 576 strength games.
- 384 heads-up arena games.
- 192 pressure games, 96 on each build.

That is 1,152 games in all. The RU141 pressure lines carry the revision
`2ba6b40b558c`, because that checkout was detached.

## Method

- `scripts/pin-heuristic.sh 2ba6b40b55` ran in a checkout of `fbb733bd6`. It compiled unchanged and was not committed.
- Decks came from the `work/s82-cards` dump, with its 35 `reversible_card` printings flattened to their front face. All six tables loaded on both builds.
- The box has 4 cores and 15 GB. Strength ran first, four processes at once. Heads-up ran next, three at a time. A suite run beside it was killed for memory and rerun alone. Pressure ran last, four at a time.

## Reading with strength16–37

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
- strength36 (139–140 and the PRs around them, against 138): +6, heads-up −11
- strength37 (140–141 and the PRs around them, against 139): 0, heads-up −7
- **strength38 (142–144 and the PRs around them, against 141): −2 (−31 to +26), heads-up 0 (−35 to +35)**
