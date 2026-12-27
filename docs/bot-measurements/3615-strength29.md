# #3615 strength29: roll-up 128 against roll-up 123

Measurement only: no code changes. Develop at roll-up 128 (`ad95f922e`, #8660) is
measured against develop at roll-up 123 (`831d5b612`, #8603), which is
strength27's measured build and strength28's pin. Run on 2026-12-27 UTC.

**Result: no regression.** Four-seat games are +16 Elo (−13 to +44), heads-up is
−7 Elo (−42 to +27), and both intervals cover 50%. The suite is +6 with 0 new
misses. The pile-on at the seat with the fewest blockers has not changed.

## Four-seat (multiplayer): six precon tables, 576 games

`boteval strength --tables precon --no-suite --parallel 1 --seeds 12` ran as four
processes at `--seed` 790400, 790412, 790424 and 790436. That gives fresh deals
790400–790447 at every table, each one played in both seatings. Every process had
`GOMAXPROCS=1` and `GOMEMLIMIT=3000MiB`. There were 0 stalls and 0 draws, and the
mean winning turn was 12.2 for both builds.

| deals | RU128 / RU123 | share (Wilson 95%) | Elo (95%) | pairs (RU128 both / RU123 both / split) |
|---|---|---|---|---|
| 790400–790411 | 75 / 69 | 52.1% (44.0–60.1) | +14 (−42 to +71) | 5 / 2 / 65 |
| 790412–790423 | 78 / 66 | 54.2% (46.0–62.1) | +29 (−28 to +86) | 7 / 1 / 64 |
| 790424–790435 | 73 / 71 | 50.7% (42.6–58.7) | +5 (−52 to +61) | 2 / 1 / 69 |
| 790436–790447 | 75 / 69 | 52.1% (44.0–60.1) | +14 (−42 to +71) | 3 / 0 / 69 |
| **all** | **301 / 275** | **52.3% (48.2–56.3)** | **+16 (−13 to +44)** | 17 / 4 / 267 |

By table, 96 games each. No table is significant.

| table | RU128 / RU123 | share (Wilson 95%) | Elo (95%) |
|---|---|---|---|
| BLC | 52 / 44 | 54.2% (44.2–63.8) | +29 (−40 to +98) |
| LCC | 48 / 48 | 50.0% (40.2–59.8) | 0 (−69 to +69) |
| MKC | 49 / 47 | 51.0% (41.2–60.8) | +7 (−62 to +76) |
| OTC | 50 / 46 | 52.1% (42.2–61.8) | +14 (−55 to +84) |
| DSC | 51 / 45 | 53.1% (43.2–62.8) | +22 (−47 to +91) |
| M3C | 51 / 45 | 53.1% (43.2–62.8) | +22 (−47 to +91) |

## Heads-up: 384 games

This is strength23–28's setup with the same deals:
- `boteval arena --seats heuristic,heuristic-pinned`, then the same with the seats swapped.
- Six two-deck lineups: `blc-animated-army`/`blc-family-matters`, `lcc-blood-rites`/`lcc-explorers-of-the-deep`, `mkc-blame-game`/`mkc-deep-clue-sea`, `otc-most-wanted`/`otc-desert-bloom`, `dsc-endless-punishment`/`dsc-miracle-worker` and `m3c-tricky-terrain`/`m3c-graveyard-overdrive`.
- Deals 788000 + 100·lineup + 0–31, lockstep, 40 life, turn budget 60, `--block-grace 0`, `GOMAXPROCS=1`.

Every game was decided. The mean winning turn was 9.9 for RU128 and 10.2 for RU123.

| lineup | RU128 / RU123 | share (Wilson 95%) | Elo (95%) | pairs (RU128 both / RU123 both / split) |
|---|---|---|---|---|
| BLC | 34 / 30 | 53.1% (41.1–64.8) | +22 (−63 to +106) | 2 / 0 / 30 |
| LCC | 31 / 33 | 48.4% (36.6–60.4) | −11 (−95 to +73) | 0 / 1 / 31 |
| MKC | 31 / 33 | 48.4% (36.6–60.4) | −11 (−95 to +73) | 0 / 1 / 31 |
| OTC | 29 / 35 | 45.3% (33.7–57.4) | −33 (−117 to +52) | 0 / 3 / 29 |
| DSC | 33 / 31 | 51.6% (39.6–63.4) | +11 (−73 to +95) | 1 / 0 / 31 |
| M3C | 30 / 34 | 46.9% (35.2–58.9) | −22 (−106 to +63) | 0 / 2 / 30 |
| **all** | **188 / 196** | **49.0% (44.0–53.9)** | **−7 (−42 to +27)** | 3 / 7 / 182 |

Heads-up is even within noise. strength28 measured RU126 at 192 / 192 on the same
deals, so roll-ups 127–128 cost two-player play at most a few deals: 182 of the 192
deals still split by seat order. Of the ten deals one build won in both seatings,
7 went to RU123, and 3 of those were OTC. That is too few to file a cause.

## The suite

`boteval strength --no-games` on `ad95f922e` against the RU123 pin: **2760 / 2956**,
against the pin's 2754 (+6), with **0 new misses**. Judged is 2356 against 2351 and
choice is 86 against 85. Combat 94, targeting 111, mana 73 and multiplayer 40 are
equal. 196 misses are known.

## Pile-on pressure (#7943, #8030)

This is focus1's `boteval arena --pressure` setup, unchanged:
- Four seats, lockstep, `--rotate`, `--block-grace 0`, turn budget 40, 40 life, `GOMAXPROCS=1`.
- Three lineups × four deck shifts × four rotated games, which is 48 games a split, on seeds `8030000 + 100·lineup + 10·shift + game`.
- The watched seat is contestant 0: the heuristic in split A, and `random`, the seat with the fewest blockers, in split B.

I ran both builds here, and all 192 games ended normally. The excess uses
strength24–28's formula:
- Count each round that starts with all four seats alive.
- A seat's loss is its life at the round's start minus its life at the next round's start, or its final life if there is no next round. The later life is clamped at 0, and so is the loss.
- The excess is the watched seat's loss minus the mean of the other three, with a 95% normal interval over rounds.

Dogpiles come from `boteval pressure --watch 0`.

| split | build | four-alive rounds | excess on watched, life/round (95%) | life lost watched / other | dogpile rounds (on watched) |
|---|---|---|---|---|---|
| A heuristic | RU123 → RU128 | 395 → 393 | −0.08 ± 0.48 → −0.04 ± 0.48 | 2.81/2.89 → 2.87/2.91 | 3/139 (2) → 2/141 (2) |
| **B random (fewest blockers)** | RU123 → RU128 | 362 → 362 | **+1.76 ± 0.61 → +1.75 ± 0.62** | 3.90/2.14 → 3.91/2.16 (1.82× → 1.81×) | **3/97 (3) → 3/97 (3)** |

My RU123 rerun reproduced strength27's and strength28's RU123 rows exactly. In
split B, 34 of the 48 games were identical on both builds (same winner, turn and
final life) and 44 had the same winner. In split A the counts were 27 and 39.
**Roll-ups 124–128 left the pile-on where spread2 put it.** The weak seat still
loses about 1.8× an average seat's life each round, and dogpiles stay at 3.

## Method

- `scripts/pin-heuristic.sh 831d5b612` ran in a scratch worktree of `ad95f922e`. It compiled unchanged and was not committed.
- Decks came from the `work/s82-cards` dump, with its 35 `reversible_card` printings flattened to their front face. All six tables loaded on both builds.
- The box has 4 cores and 15 GB. Strength ran first, four processes at once. Heads-up and pressure ran four at a time after that, and the suite ran last.

## Reading with strength16–28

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
- **strength29 (124–128 against 123): +16 (−13 to +44), heads-up −7 (−42 to +27)**
