# #3615 strength39: develop after roll-ups 145–148 against roll-up 144

Measurement only: no code changes. Develop at `59d67a2f5` (roll-up 147, #9951)
and at `f957d3f65` (roll-up 148, #9964) is measured against the heuristic
pinned at roll-up 144 (`fbb733bd68`, #9924). The span is roll-ups 145 (#9939),
146 (#9945), 147 (#9951) and 148 (#9964), with no other first-parent commits.
`server/internal/aiseat` changed by 83 files across 145–147. Roll-up 148 landed
while the RU147 games were running, so it got a second, smaller set on the same
deals. Run on 2026-12-28 UTC, 21:35–00:10.

**Result: no regression.** Four-seat games are 282 / 294 at RU147, −7 Elo
(−36 to +21), and 144 / 144 at RU148 on half of those deals, 0 Elo (−40 to
+40). Heads-up is exactly even on both builds, 192 / 192, 0 Elo (−35 to +35).
Every interval covers 50%. There were no stalls, no draws and no crashes.

## Four-seat (multiplayer): six precon tables, 576 games at RU147

`boteval strength --tables precon --no-suite --parallel 1 --seeds 12` ran as four
processes at `--seed` 790880, 790892, 790904 and 790916. That gives fresh deals
790880–790927 at every table (strength38 used 790832–790879), each one played in
both seatings. Every process had `GOMAXPROCS=1` and `GOMEMLIMIT=3000MiB`. There
were 0 stalls and 0 draws. The mean winning turn was 12.1 for develop and 12.2
for RU144.

| deals | develop / RU144 | share (Wilson 95%) | Elo (95%) | pairs (develop both / RU144 both / split) |
|---|---|---|---|---|
| 790880–790891 | 73 / 71 | 50.7% (42.6–58.7) | +5 (−52 to +61) | 1 / 0 / 71 |
| 790892–790903 | 69 / 75 | 47.9% (39.9–56.0) | −14 (−71 to +42) | 1 / 4 / 67 |
| 790904–790915 | 68 / 76 | 47.2% (39.2–55.3) | −19 (−76 to +37) | 1 / 5 / 66 |
| 790916–790927 | 72 / 72 | 50.0% (41.9–58.1) | 0 (−56 to +56) | 3 / 3 / 66 |
| **all** | **282 / 294** | **49.0% (44.9–53.0)** | **−7 (−36 to +21)** | 6 / 12 / 270 |

By table, 96 games each. No table is significant.

| table | develop / RU144 | share (Wilson 95%) | Elo (95%) | one-sided (develop / RU144) |
|---|---|---|---|---|
| BLC | 45 / 51 | 46.9% (37.2–56.8) | −22 (−91 to +47) | 1 / 4 |
| LCC | 50 / 46 | 52.1% (42.2–61.8) | +14 (−55 to +84) | 2 / 0 |
| MKC | 47 / 49 | 49.0% (39.2–58.8) | −7 (−76 to +62) | 0 / 1 |
| OTC | 46 / 50 | 47.9% (38.2–57.8) | −14 (−84 to +55) | 1 / 3 |
| DSC | 50 / 46 | 52.1% (42.2–61.8) | +14 (−55 to +84) | 2 / 0 |
| M3C | 44 / 52 | 45.8% (36.2–55.8) | −29 (−98 to +40) | 0 / 4 |

270 of 288 deals split by seat order. Eighteen went to one build in both seatings:
- Develop (6): BLC 790917; LCC 790883, 790892; OTC 790921; DSC 790910, 790919.
- RU144 (12): BLC 790894, 790896, 790911, 790919; MKC 790914; OTC 790895, 790899, 790912; M3C 790904, 790909, 790919, 790925.

They split 6 to 12, p = 0.24 on a two-sided sign test, so nothing is filed.
**BLC is the table to watch.** It was 0 to 3 in strength38 (develop RU144
against RU141) and is 1 to 4 here, a different pin and fresh deals: 1 to 7
over the two rounds, p = 0.07. Its share is inside its interval both times.

## Roll-up 148: the same deals, 288 games

Roll-up 148 (#9964) merged at about 22:50 UTC. `boteval` was rebuilt at
`f957d3f65` with the same pin and replayed deals 790880–790903 (two processes,
the same flags). **284 of the 288 games had the same winner as at RU147.** The
four that changed are LCC 790890 and 790899 (swapped), which went to develop,
and DSC 790894 in both seatings, which swapped winners.

| build, deals 790880–790903 | develop / RU144 | share (Wilson 95%) | Elo (95%) | pairs (develop both / RU144 both / split) |
|---|---|---|---|---|
| RU147 | 142 / 146 | 49.3% (43.6–55.1) | −5 (−45 to +35) | 2 / 4 / 138 |
| **RU148** | **144 / 144** | **50.0% (44.3–55.7)** | **0 (−40 to +40)** | 4 / 4 / 136 |

The mean winning turn at RU148 was 11.9 for develop and 12.1 for RU144. There
were 0 stalls and 0 draws.

## Heads-up: 384 games on each build

This is strength23–38's setup with the same deals:
- `boteval arena --seats heuristic,heuristic-pinned`, then the same with the seats swapped.
- Six two-deck lineups: `blc-animated-army`/`blc-family-matters`, `lcc-blood-rites`/`lcc-explorers-of-the-deep`, `mkc-blame-game`/`mkc-deep-clue-sea`, `otc-most-wanted`/`otc-desert-bloom`, `dsc-endless-punishment`/`dsc-miracle-worker` and `m3c-tricky-terrain`/`m3c-graveyard-overdrive`.
- Deals 788000 + 100·lineup + 0–31, lockstep, 40 life, turn budget 60, `--block-grace 0`, `GOMAXPROCS=1`.

Every game was decided. The mean winning turn was 10.1 for both builds.

| lineup | RU147 / RU144 | RU148 / RU144 | share (Wilson 95%) | Elo (95%) | pairs (develop both / RU144 both / split) |
|---|---|---|---|---|---|
| BLC | 32 / 32 | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| LCC | 32 / 32 | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| MKC | 32 / 32 | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| OTC | 32 / 32 | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| DSC | 32 / 32 | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| M3C | 32 / 32 | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| **all** | **192 / 192** | **192 / 192** | **50.0% (45.0–55.0)** | **0 (−35 to +35)** | 0 / 0 / 192 |

The share, Elo and pairs columns are the same on both builds. All 384 deals split
by seat order on both. Between the builds, 382 of the 384 games had the same
winner and turn; the other two had the same winner a turn apart.

## Not run this round

The suite (`boteval strength --no-games`) and the #7943 pile-on pressure set
were not run, to keep the round inside its time box. Strength38's suite and
pressure numbers are the latest.

## Tests

Full `go test ./...` passed on develop `f957d3f65` (roll-up 148), with the
pinned copy reverted (it was built in a separate checkout and not committed).
This round adds no tests.

## Games tally

Every run wrote its own lines under [`games-tally/`](games-tally/), in 30 new files:
- 576 strength games at RU147 and 288 at RU148.
- 384 heads-up arena games on each build.

That is 1,632 games in all.

## Method

- `scripts/pin-heuristic.sh fbb733bd68` ran in checkouts of `59d67a2f5` and `f957d3f65`. It compiled unchanged on both and was not committed.
- Decks came from the `work/s82-cards` dump, with its 35 `reversible_card` printings flattened to their front face. All six tables loaded on both builds.
- The box has 4 cores and 15 GB. RU147 strength ran first, four processes at once, then heads-up, four at a time. RU148 strength ran two at a time beside the full `go test ./...`, then RU148 heads-up, four at a time.

## Reading with strength16–38

Measured four-seat Elo for each span:
- strength30 (129–130 against 128): −2, heads-up 0
- strength31 (131–133 and seven PRs, against 130): 0, heads-up −4
- strength32 (134 and the PRs after it, against 133): +5, heads-up +5
- strength33 (134–135 and the PRs around them, against 133): +8, heads-up +7
- strength34 (136 and the PRs around it, against 135): +2, heads-up 0
- strength35 (137–138 and the PRs around them, against 136): +12, heads-up +4
- strength36 (139–140 and the PRs around them, against 138): +6, heads-up −11
- strength37 (140–141 and the PRs around them, against 139): 0, heads-up −7
- strength38 (142–144 and the PRs around them, against 141): −2, heads-up 0
- **strength39 (145–147 against 144): −7 (−36 to +21), heads-up 0 (−35 to +35); 148 on half the deals: 0 (−40 to +40), heads-up 0 (−35 to +35)**

strength16–29 are listed in [3615-strength37.md](3615-strength37.md).
Strength38 is queued as `feat/bot-r11-strength38-1`.
