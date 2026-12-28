# #3615 strength31: develop after roll-up 133 against roll-up 130

Measurement only: no code changes. Develop at `ab4f50e11` (#8632) is measured
against develop at roll-up 130 (`03835e445`, #8694), which is strength30's
measured build. The span is roll-ups 131 (#8711), 132 (#8728) and 133 (#8745),
plus the seven PRs merged straight to develop after roll-up 133: #8626, #8639,
#8751, #8748, #8749, #8637 (the bot's expected draws read the library cards it
knows) and #8632. Run on 2026-12-27 UTC.

**Result: no regression.** Four-seat games are exactly even at 288 / 288, which is
0 Elo (−28 to +28). Heads-up is −4 Elo (−38 to +31). Both intervals cover 50%.
The suite is +3 with 0 new misses. The pile-on at the seat with the fewest
blockers has not changed.

## Four-seat (multiplayer): six precon tables, 576 games

`boteval strength --tables precon --no-suite --parallel 1 --seeds 12` ran as four
processes at `--seed` 790496, 790508, 790520 and 790532. That gives fresh deals
790496–790543 at every table (strength30 used 790448–790495), each one played in
both seatings. Every process had `GOMAXPROCS=1` and `GOMEMLIMIT=3000MiB`. There
were 0 stalls and 0 draws. The mean winning turn was 12.5 for develop and 12.6
for RU130.

| deals | develop / RU130 | share (Wilson 95%) | Elo (95%) | pairs (develop both / RU130 both / split) |
|---|---|---|---|---|
| 790496–790507 | 74 / 70 | 51.4% (43.3–59.4) | +10 (−47 to +66) | 3 / 1 / 68 |
| 790508–790519 | 73 / 71 | 50.7% (42.6–58.7) | +5 (−52 to +61) | 3 / 2 / 67 |
| 790520–790531 | 72 / 72 | 50.0% (41.9–58.1) | 0 (−56 to +56) | 0 / 0 / 72 |
| 790532–790543 | 69 / 75 | 47.9% (39.9–56.0) | −14 (−71 to +42) | 2 / 5 / 65 |
| **all** | **288 / 288** | **50.0% (45.9–54.1)** | **0 (−28 to +28)** | 8 / 8 / 272 |

By table, 96 games each. No table is significant.

| table | develop / RU130 | share (Wilson 95%) | Elo (95%) |
|---|---|---|---|
| BLC | 51 / 45 | 53.1% (43.2–62.8) | +22 (−47 to +91) |
| LCC | 48 / 48 | 50.0% (40.2–59.8) | 0 (−69 to +69) |
| MKC | 47 / 49 | 49.0% (39.2–58.8) | −7 (−76 to +62) |
| OTC | 47 / 49 | 49.0% (39.2–58.8) | −7 (−76 to +62) |
| DSC | 48 / 48 | 50.0% (40.2–59.8) | 0 (−69 to +69) |
| M3C | 47 / 49 | 49.0% (39.2–58.8) | −7 (−76 to +62) |

272 of 288 deals split by seat order. Sixteen deals went to one build in both
seatings, eight each:
- Develop: BLC 790501, 790518, 790532 and 790533 (`blc-peace-offering` won one
  seating of each), DSC 790498 and 790499 (`dsc-death-toll` won one seating of
  each), LCC 790515 and M3C 790514.
- RU130: BLC 790504, DSC 790518 and 790533, M3C 790509 and 790541
  (`m3c-graveyard-overdrive` won one seating of each), LCC 790537, MKC 790535
  and OTC 790536.

That is even, and too few on any one deck to file a cause.

## Heads-up: 384 games

This is strength23–30's setup with the same deals:
- `boteval arena --seats heuristic,heuristic-pinned`, then the same with the seats swapped.
- Six two-deck lineups: `blc-animated-army`/`blc-family-matters`, `lcc-blood-rites`/`lcc-explorers-of-the-deep`, `mkc-blame-game`/`mkc-deep-clue-sea`, `otc-most-wanted`/`otc-desert-bloom`, `dsc-endless-punishment`/`dsc-miracle-worker` and `m3c-tricky-terrain`/`m3c-graveyard-overdrive`.
- Deals 788000 + 100·lineup + 0–31, lockstep, 40 life, turn budget 60, `--block-grace 0`, `GOMAXPROCS=1`.

Every game was decided. The mean winning turn was 10.0 for both builds.

| lineup | develop / RU130 | share (Wilson 95%) | Elo (95%) | pairs (develop both / RU130 both / split) |
|---|---|---|---|---|
| BLC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| LCC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| MKC | 31 / 33 | 48.4% (36.6–60.4) | −11 (−95 to +73) | 0 / 1 / 31 |
| OTC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| DSC | 31 / 33 | 48.4% (36.6–60.4) | −11 (−95 to +73) | 0 / 1 / 31 |
| M3C | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 1 / 1 / 30 |
| **all** | **190 / 194** | **49.5% (44.5–54.5)** | **−4 (−38 to +31)** | 1 / 3 / 188 |

188 of 192 deals split by seat order. The four one-sided deals are MKC 788222,
DSC 788430 and M3C 788514 for RU130, and M3C 788525 for develop. strength30 had
every one of these 192 deals split, so roll-ups 131–133 changed the play on four
of them. That is too few to file a cause.

## The suite

`boteval strength --no-games` on `ab4f50e11` against the RU130 pin: **2762 / 2956**,
against the pin's 2759 (+3), with **0 new misses**. Judged is 2358 against 2356,
and choice is 86 against 85. Combat 94, targeting 111, mana 73 and multiplayer 40
are equal. 194 misses are known (strength30 listed 196).

## Pile-on pressure (#7943, #8030)

This is focus1's `boteval arena --pressure` setup, unchanged:
- Four seats, lockstep, `--rotate`, `--block-grace 0`, turn budget 40, 40 life, `GOMAXPROCS=1`.
- Three lineups × four deck shifts × four rotated games, which is 48 games a split, on seeds `8030000 + 100·lineup + 10·shift + game`.
- The lineups are focus1's L0–L2 from #8030. Shift `s` seats deck `(k+s) mod 4` of the lineup in contestant `k`'s place.
- The watched seat is contestant 0: the heuristic in split A, and `random`, the seat with the fewest blockers, in split B. Under `--rotate` it sits at position `game mod 4`.

Both builds ran here, RU130 from its own checkout. All 192 games ended normally,
with no stalls. The excess uses strength24–30's formula:
- Count each round that starts with all four seats alive.
- A seat's loss is its life at the round's start minus its life at the next round's start, or its final life if there is no next round. The later life is clamped at 0, and so is the loss.
- The excess is the watched seat's loss minus the mean of the other three, with a 95% normal interval over rounds.

Dogpiles (three or more seats attacking, all at one seat, in a four-alive round)
come from `boteval pressure --watch 0`.

| split | build | four-alive rounds | excess on watched, life/round (95%) | life lost watched / other | dogpile rounds (on watched) |
|---|---|---|---|---|---|
| A heuristic | RU130 → develop | 394 → 392 | +0.03 ± 0.48 → −0.07 ± 0.48 | 2.92/2.89 → 2.83/2.90 | 3/139 (2) → 3/140 (2) |
| **B random (fewest blockers)** | RU130 → develop | 362 → 364 | **+1.75 ± 0.62 → +1.75 ± 0.62** | 3.91/2.16 → 3.93/2.17 (1.81× → 1.81×) | **3/97 (3) → 3/101 (3)** |

My RU130 rerun reproduced strength30's RU130 rows exactly. In split B, 42 of the 48
games were identical on both builds (same winner, turn and final life), and all
48 had the same winner. In split A the counts were 39 and 45.
**Roll-ups 131–133 left the pile-on where spread2 put it.** The weak seat still
loses about 1.8× an average seat's life each round, and dogpiles stay at 3.

## Games tally

Every run wrote its own lines under [`games-tally/`](games-tally/): 576 strength
games, 384 heads-up arena games and 192 pressure games (96 on each build). The
RU130 pressure lines carry the revision `03835e4451ad`, because that checkout was
detached. That is 1,152 games in all.

## Method

- `scripts/pin-heuristic.sh 03835e445` ran in the checkout of `ab4f50e11`. It compiled unchanged and was not committed.
- Decks came from the `work/s82-cards` dump, with its 35 `reversible_card` printings flattened to their front face. All six tables loaded on both builds.
- The box has 4 cores and 15 GB. Strength ran first, four processes at once. Heads-up and pressure ran four at a time after that, and the suite ran last.

## Reading with strength16–30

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
- **strength31 (131–133 and seven PRs, against 130): 0 (−28 to +28), heads-up −4 (−38 to +31)**
