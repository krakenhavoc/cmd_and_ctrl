# #3615 strength40: develop at roll-up 149 against roll-up 148

Measurement only: no code changes. Develop at `5e18f9b42` (roll-up 149, #9976,
merged 2026-12-28 23:12Z) is measured against the heuristic pinned at roll-up 148
(`f957d3f65`, #9964). Develop's head was exactly roll-up 149 for the whole run,
so the span is that one roll-up: 11 items, 35 files under `aiseat/`. Run on
2026-12-28/29 UTC, 23:35–01:35.

**Result: no regression.** Four-seat games are exactly even at 288 / 288, 0 Elo
(−28 to +28). Heads-up is exactly even at 192 / 192, 0 Elo (−35 to +35). Both
intervals cover 50%. The suite is +1 with 0 new misses. There were no stalls, no
draws and no crashes.

## Four-seat (multiplayer): six precon tables, 576 games

`boteval strength --tables precon --no-suite --parallel 1 --seeds 12` ran as four
processes at `--seed` 790880, 790892, 790904 and 790916. These are the deals
strength39 used (790880–790927), each one played in both seatings. Every process
had `GOMAXPROCS=1` and `GOMEMLIMIT=3000MiB`. There were 0 stalls and 0 draws. The
mean winning turn was 12.2 for both builds.

The 790892 process was killed for memory at game 134 of 144, when the heads-up
runs started beside it. Its first 134 games are read from its log. The 10 it
did not play (M3C, deals 790899–790903) were replayed as a one-table run,
`--tables m3c-tricky-terrain,m3c-graveyard-overdrive,m3c-eldrazi-incursion,m3c-creative-energy
--seeds 8 --seed 790896`. The strength runner rotates chairs by the deal's index
mod 4, and 790896 − 790892 = 4, so every replayed deal has its original seating.
The overlap (deals 790896–790898, 6 games) reproduced the killed run's winners
and turns exactly.

| deals | develop / RU148 | share (Wilson 95%) | Elo (95%) | pairs (develop both / RU148 both / split) |
|---|---|---|---|---|
| 790880–790891 | 72 / 72 | 50.0% (41.9–58.1) | 0 (−56 to +56) | 0 / 0 / 72 |
| 790892–790903 | 72 / 72 | 50.0% (41.9–58.1) | 0 (−56 to +56) | 0 / 0 / 72 |
| 790904–790915 | 71 / 73 | 49.3% (41.3–57.4) | −5 (−61 to +52) | 0 / 1 / 71 |
| 790916–790927 | 73 / 71 | 50.7% (42.6–58.7) | +5 (−52 to +61) | 1 / 0 / 71 |
| **all** | **288 / 288** | **50.0% (45.9–54.1)** | **0 (−28 to +28)** | 1 / 1 / 286 |

By table, 96 games each. No table is significant.

| table | develop / RU148 | share (Wilson 95%) | Elo (95%) | one-sided (develop / RU148) |
|---|---|---|---|---|
| BLC | 48 / 48 | 50.0% (40.2–59.8) | 0 (−69 to +69) | 0 / 0 |
| LCC | 48 / 48 | 50.0% (40.2–59.8) | 0 (−69 to +69) | 0 / 0 |
| MKC | 48 / 48 | 50.0% (40.2–59.8) | 0 (−69 to +69) | 0 / 0 |
| OTC | 49 / 47 | 51.0% (41.2–60.8) | +7 (−62 to +76) | 1 / 0 |
| DSC | 48 / 48 | 50.0% (40.2–59.8) | 0 (−69 to +69) | 0 / 0 |
| M3C | 47 / 49 | 49.0% (39.2–58.8) | −7 (−76 to +62) | 0 / 1 |

286 of 288 deals split by seat order. Two went to one build in both seatings:
OTC 790916 to develop and M3C 790904 to RU148.

**BLC**, the table strength38 and strength39 asked to watch, is 48 / 48 with no
one-sided deal. That doesn't settle their 1-to-7 lean, though. Those rounds
measured against pins three or four roll-ups back, while RU148 and RU149 play
almost the same games (286 of 288 deals split). To test the BLC lean directly,
strength41 should play BLC against an older pin (RU141 or RU144) on fresh deals.

## Heads-up: 384 games

This is strength23–39's setup with the same deals:
- `boteval arena --seats heuristic,heuristic-pinned`, then the same with the seats swapped.
- Six two-deck lineups: `blc-animated-army`/`blc-family-matters`, `lcc-blood-rites`/`lcc-explorers-of-the-deep`, `mkc-blame-game`/`mkc-deep-clue-sea`, `otc-most-wanted`/`otc-desert-bloom`, `dsc-endless-punishment`/`dsc-miracle-worker` and `m3c-tricky-terrain`/`m3c-graveyard-overdrive`.
- Deals 788000 + 100·lineup + 0–31, lockstep, 40 life, turn budget 60, `--block-grace 0`, `GOMAXPROCS=1`, three at a time.

Every game was decided. The mean winning turn was 10.0 for both builds.

| lineup | develop / RU148 | share (Wilson 95%) | Elo (95%) | pairs (develop both / RU148 both / split) |
|---|---|---|---|---|
| BLC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| LCC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| MKC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| OTC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| DSC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| M3C | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| **all** | **192 / 192** | **50.0% (45.0–55.0)** | **0 (−35 to +35)** | 0 / 0 / 192 |

All 192 deals split by seat order.

## The suite

`boteval strength --no-games` on `5e18f9b42` against the RU148 pin: **2809 / 2999**,
against the pin's 2808 (+1), with **0 new misses**. Choice is 88 against 87.
Combat 98, targeting 118, mana 74, multiplayer 42 and judged 2389 are equal.
190 misses are known.

## Not run

The #7943 pile-on pressure set was not run, to stay within the time box.
Strength38's numbers are still the latest.

## Games tally

The runs wrote 16 new files under [`games-tally/`](games-tally/):
- 448 strength games: three full runs of 144, and the 16-game M3C replay.
- 384 heads-up arena games.

That is 832 games. The killed 790892 process wrote no tally line, so its 134
games aren't counted. Four heads-up runs that were stopped to protect the
strength runs had written one-game partial lines; I deleted those because the
complete runs replaced them.

## Method

- `scripts/pin-heuristic.sh f957d3f65` ran in a checkout of `5e18f9b42`. It compiled unchanged and was not committed.
- Decks came from the `work/s82-cards` dump, with its 35 `reversible_card` printings flattened to their front face. All six tables loaded on both builds.
- The box has 4 cores and 15 GB. Strength ran first, four processes at once. Heads-up ran next, three at a time, then the suite alone.

## Reading with strength16–39

Measured four-seat Elo for each span, from strength28 on (strength38's report lists the earlier ones):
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
- strength38 (142–144 and the PRs around them, against 141): −2, heads-up 0
- strength39 (145–147 against 144): −7, heads-up 0; 148 against 144 on half the deals: 0, heads-up 0
- **strength40 (149 against 148): 0 (−28 to +28), heads-up 0 (−35 to +35)**
