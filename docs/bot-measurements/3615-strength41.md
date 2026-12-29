# #3615 strength41: roll-up 150 against roll-up 149

Measurement only: no code changes. Develop at `9c5cdc3a5` (roll-up 150, #9998)
is measured against the heuristic pinned at roll-up 149 (`5e18f9b42`, #9976).
Roll-up 150's eleven items are bot273-4, tap91-2, bot279-2, tap95-1, trig131-1,
data142-1, tap96-1, bot280-1, judged122-1, data143-1 and bot282-1. They change
52 files under `server/internal/aiseat` (+1,504 / −32). Roll-up 151 (#10006,
`8e7b13e0a`) merged during the run and isn't measured. Run on 2026-12-29 UTC,
01:30–03:45.

**Result: no regression beyond noise.** Four-seat games are 280 / 296, −10 Elo
(−38 to +19). Heads-up is 193 / 191, +2 Elo (−33 to +37). The suite is +7
with 0 new misses. Every interval covers 50%, so there was nothing to bisect.
There were no stalls, no draws and no crashes.

Unlike RU149 against RU148 (strength40: 286 of 288 deals split by seat order),
roll-up 150 changes a lot of games. 36 four-seat deals went to one build in
both seatings, split 14 to 22. That's p = 0.24 on a two-sided sign test, so
nothing is filed.

## Four-seat (multiplayer): six precon tables, 576 games

These are strength39's and strength40's deals, 790880–790927, each one played in
both seatings, with `boteval strength --tables precon --no-suite --parallel 1
--seeds 12` at `--seed` 790880, 790892, 790904 and 790916. Every process had
`GOMAXPROCS=1` and `GOMEMLIMIT=3000MiB`. There were 0 stalls and 0 draws. The
mean winning turn was 12.1 for develop and 12.2 for RU149.

The four processes were stopped by the session's 30-minute limit on background
jobs, after BLC and LCC (tables 0 and 1) and part of MKC. BLC and LCC are read
from those logs. MKC, OTC, DSC and M3C were then run as one-table jobs,
`--tables <the four decks> --seeds 12`, at the same four `--seed` values, so
every deal has its original index and seating. MKC was replayed in full. The
62 MKC games the stopped runs had finished reproduced exactly, with the same
winners and turns. The other 4 were cut off mid-game when the runs stopped.

| deals | develop / RU149 | share (Wilson 95%) | Elo (95%) | pairs (develop both / RU149 both / split) |
|---|---|---|---|---|
| 790880–790891 | 75 / 69 | 52.1% (44.0–60.1) | +14 (−42 to +71) | 5 / 2 / 65 |
| 790892–790903 | 72 / 72 | 50.0% (41.9–58.1) | 0 (−56 to +56) | 4 / 4 / 64 |
| 790904–790915 | 67 / 77 | 46.5% (38.6–54.7) | −24 (−81 to +32) | 4 / 9 / 59 |
| 790916–790927 | 66 / 78 | 45.8% (37.9–54.0) | −29 (−86 to +28) | 1 / 7 / 64 |
| **all** | **280 / 296** | **48.6% (44.6–52.7)** | **−10 (−38 to +19)** | 14 / 22 / 252 |

By table, 96 games each. No table is significant.

| table | develop / RU149 | share (Wilson 95%) | Elo (95%) | one-sided (develop / RU149) |
|---|---|---|---|---|
| BLC | 46 / 50 | 47.9% (38.2–57.8) | −14 (−84 to +55) | 3 / 5 |
| LCC | 45 / 51 | 46.9% (37.2–56.8) | −22 (−91 to +47) | 2 / 5 |
| MKC | 50 / 46 | 52.1% (42.2–61.8) | +14 (−55 to +84) | 3 / 1 |
| OTC | 48 / 48 | 50.0% (40.2–59.8) | 0 (−69 to +69) | 2 / 2 |
| DSC | 43 / 53 | 44.8% (35.2–54.7) | −36 (−106 to +33) | 4 / 9 |
| M3C | 48 / 48 | 50.0% (40.2–59.8) | 0 (−69 to +69) | 0 / 0 |

The 36 deals that went to one build in both seatings:
- Develop (14): BLC 790882, 790886, 790911; LCC 790903, 790913; MKC 790894, 790914, 790926; OTC 790883, 790886; DSC 790883, 790894, 790903, 790909.
- RU149 (22): BLC 790897, 790909, 790910, 790915, 790924; LCC 790901, 790912, 790915, 790922, 790926; MKC 790893; OTC 790915, 790919; DSC 790880, 790886, 790892, 790904, 790905, 790914, 790918, 790919, 790927.

**DSC is the table to watch.** It's 4 to 9 (p = 0.27) and −36 Elo, inside its
interval. strength40 had DSC at 48 / 48 with no one-sided deal against RU148.

## BLC against an older pin: 64 games on fresh deals

strength40 asked for this. strength38 and strength39 had BLC's one-sided deals
at 1 to 7 against pins three or four roll-ups back (p = 0.07). The same RU150
build was pinned at roll-up 144 (`fbb733bd68`, strength39's pin) and played on
the BLC table only, `--tables blc-animated-army,blc-family-matters,blc-peace-offering,blc-squirreled-away
--no-suite --parallel 1 --seeds 16`, at `--seed` 790928 and 790944. Those are
fresh deals, 790928–790959, each one played in both seatings.

| set | develop / RU144 | share (Wilson 95%) | Elo (95%) | pairs (develop both / RU144 both / split) |
|---|---|---|---|---|
| BLC, deals 790928–790959 | 31 / 33 | 48.4% (36.6–60.4) | −11 (−95 to +73) | 3 / 4 / 25 |

**The lean doesn't grow.** It's 3 to 4 here: develop won 790932, 790946 and
790949 both ways, and RU144 won 790928, 790937, 790940 and 790943. Over the
three rounds that's 4 to 11, p = 0.12 on a two-sided sign test. With RU149 as
the pin, BLC was 3 to 5 this round (above). I filed nothing. There were 0 stalls
and 0 draws. The mean winning turn was 12.7 for develop and 12.6 for RU144.

## Heads-up: 384 games

This is strength23–40's setup with the same deals:
- `boteval arena --seats heuristic,heuristic-pinned`, then the same with the seats swapped.
- Six two-deck lineups: `blc-animated-army`/`blc-family-matters`, `lcc-blood-rites`/`lcc-explorers-of-the-deep`, `mkc-blame-game`/`mkc-deep-clue-sea`, `otc-most-wanted`/`otc-desert-bloom`, `dsc-endless-punishment`/`dsc-miracle-worker` and `m3c-tricky-terrain`/`m3c-graveyard-overdrive`.
- Deals 788000 + 100·lineup + 0–31, lockstep, 40 life, turn budget 60, `--block-grace 0`, `GOMAXPROCS=1`, four at a time, run before the four-seat games.

Every game was decided. The mean winning turn was 10.0.

| lineup | develop / RU149 | share (Wilson 95%) | Elo (95%) | pairs (develop both / RU149 both / split) |
|---|---|---|---|---|
| BLC | 34 / 30 | 53.1% (41.1–64.8) | +22 (−63 to +106) | 2 / 0 / 30 |
| LCC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| MKC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 1 / 1 / 30 |
| OTC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| DSC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| M3C | 31 / 33 | 48.4% (36.6–60.4) | −11 (−95 to +73) | 0 / 1 / 31 |
| **all** | **193 / 191** | **50.3% (45.3–55.2)** | **+2 (−33 to +37)** | 3 / 2 / 187 |

## The suite

`boteval strength --no-games` on `9c5cdc3a5` against the RU149 pin: **2815 / 3003**,
against the pin's 2808 (+7), with **0 new misses**. Combat is 100 against 98, mana
76 against 74, choice 88 against 87 and judged 2391 against 2389. Targeting 118
and multiplayer 42 are equal. 188 misses are known.

## Not run

The #7943 pile-on pressure set was not run, to stay within the time box.
Strength38's numbers are still the latest.

## Games tally

The runs wrote 30 new files under [`games-tally/`](games-tally/):
- 384 four-seat strength games: the sixteen one-table runs of 24.
- 64 BLC games against the RU144 pin.
- 384 heads-up arena games.

That is 832 games. The four stopped runs wrote no tally line, so the 192 BLC
and LCC games read from their logs aren't counted, nor are the MKC games they
played before stopping.

## Tests

Full `go test ./...` passed on develop `8e7b13e0a` (roll-up 151, this branch's base),
in a clean checkout with no pin (`GOTOOLCHAIN=go1.27.5 go test -p 2 -timeout 40m ./...`,
101 packages ok, exit 0). This round adds no tests, so `-count=20` doesn't apply.

## Method

- `scripts/pin-heuristic.sh 5e18f9b42` ran in a checkout of `9c5cdc3a5`, and `scripts/pin-heuristic.sh fbb733bd68` in a second one for the BLC set. Both compiled unchanged. Neither was committed.
- Decks came from the `work/s82-cards` dump, with its 35 `reversible_card` printings flattened to their front face. All six tables loaded.
- The box has 4 cores and 15 GB. Heads-up ran first, four at a time, then four-seat, four processes at once. The suite, the BLC set and `go test` ran together after that.

## Reading with strength16–40

Measured four-seat Elo for each span, from strength30 on (strength38's report lists the earlier ones):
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
- strength40 (149 against 148): 0, heads-up 0
- **strength41 (150 against 149): −10 (−38 to +19), heads-up +2 (−33 to +37)**
