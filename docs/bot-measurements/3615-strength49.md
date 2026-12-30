# #3615 strength49: roll-ups 175–179 against roll-up 174

This is a measurement only, with no code changes. Develop at `426d4d1e4` (roll-up 179, #10227)
is measured against the heuristic pinned at roll-up 174 (`27e34fd38`, #10187).
The span is roll-ups 175 (#10188), 176 (#10206), 177 (#10209), 178 (#10218) and 179, plus
the CI shard change #10190. Together they change 104 files under `server/internal/aiseat`
(+4,170 / −104). Run on 2026-12-30 UTC, 04:34–05:50.

**Result: no strength regression.** Four-seat games are 295 / 281, +8 Elo (−20 to +37).
Heads-up is 192 / 192, 0 Elo (−35 to +35). The suite is +8 with 0 new misses. There were
**no stalls, crashes or draws** in 960 games. strength48's two draws, OTC 790890 and 790918
(#10182's false CR 104.4b loop draw over Moraug's extra combats), are both decided now, in
both seatings: roll-up 177's eng10-1 fixed #10182. Nothing in 175–179 needed a bisect.

## Four-seat (multiplayer): six precon tables, 576 games

These are strength39–48's deals, 790880–790927, each one played in both
seatings, with `boteval strength --tables precon --no-suite --parallel 1
--seeds 12` at `--seed` 790880, 790892, 790904 and 790916, four processes at
once. Every process had `GOMAXPROCS=1` and `GOMEMLIMIT=3000MiB`, and all four
ran to the end (1h00m–1h04m each). There were 0 stalls and 0 draws. The mean winning
turn was 12.2.

| deals | RU179 / RU174 | share (Wilson 95%) | Elo (95%) | pairs (RU179 both / RU174 both / split) |
|---|---|---|---|---|
| 790880–790891 | 72 / 72 | 50.0% (41.9–58.1) | 0 (−56 to +56) | 5 / 5 / 62 |
| 790892–790903 | 74 / 70 | 51.4% (43.3–59.4) | +10 (−47 to +66) | 4 / 2 / 66 |
| 790904–790915 | 75 / 69 | 52.1% (44.0–60.1) | +14 (−42 to +71) | 4 / 1 / 67 |
| 790916–790927 | 74 / 70 | 51.4% (43.3–59.4) | +10 (−47 to +66) | 3 / 1 / 68 |
| **all** | **295 / 281** | **51.2% (47.1–55.3)** | **+8 (−20 to +37)** | 16 / 9 / 263 |

By table, 96 games each. No table is significant.

| table | RU179 / RU174 | share (Wilson 95%) | Elo (95%) | one-sided (RU179 / RU174) |
|---|---|---|---|---|
| BLC | 48 / 48 | 50.0% (40.2–59.8) | 0 (−69 to +69) | 3 / 3 |
| LCC | 50 / 46 | 52.1% (42.2–61.8) | +14 (−55 to +84) | 2 / 0 |
| MKC | 49 / 47 | 51.0% (41.2–60.8) | +7 (−62 to +76) | 1 / 0 |
| OTC | 51 / 45 | 53.1% (43.2–62.8) | +22 (−47 to +91) | 4 / 1 |
| DSC | 47 / 49 | 49.0% (39.2–58.8) | −7 (−76 to +62) | 0 / 1 |
| M3C | 50 / 46 | 52.1% (42.2–61.8) | +14 (−55 to +84) | 6 / 4 |

The 25 deals that went to one build in both seatings:
- RU179 (16): BLC 790880, 790882, 790897; LCC 790902, 790913; MKC 790911; OTC 790886, 790890, 790894, 790918; M3C 790889, 790895, 790912, 790913, 790923, 790926.
- RU174 (9): BLC 790891, 790903, 790912; OTC 790881; DSC 790890; M3C 790885, 790891, 790899, 790922.

That's 25 against strength48's 22 and strength47's 29. M3C is the most one-sided table
this round (10 of its 48 deals, 6 to 4); M3C 790926 went to the pin in strength48 and to
the current build now. OTC 790890 and 790918, strength48's two draws, both go to RU179 in
both seatings: the games that used to stop at a false loop draw now play on to a winner.

## Heads-up: 384 games

This is strength23–48's setup, with the same deals:
- `boteval arena --seats heuristic,heuristic-pinned`, then the same with the seats swapped.
- Six two-deck lineups: `blc-animated-army`/`blc-family-matters`, `lcc-blood-rites`/`lcc-explorers-of-the-deep`, `mkc-blame-game`/`mkc-deep-clue-sea`, `otc-most-wanted`/`otc-desert-bloom`, `dsc-endless-punishment`/`dsc-miracle-worker` and `m3c-tricky-terrain`/`m3c-graveyard-overdrive`.
- Deals 788000 + 100·lineup + 0–31, `--games 32 --lockstep --starting-life 40 --turn-budget 60 --block-grace 0`, `GOMAXPROCS=1`, four at a time, run before the four-seat games (04:34–04:44).

Every game was decided, 0 stalls. The mean winning turn was 10.2.

| lineup | RU179 / RU174 | share (Wilson 95%) | Elo (95%) | pairs (RU179 both / RU174 both / split) |
|---|---|---|---|---|
| BLC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| LCC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| MKC | 33 / 31 | 51.6% (39.6–63.4) | +11 (−73 to +95) | 1 / 0 / 31 |
| OTC | 31 / 33 | 48.4% (36.6–60.4) | −11 (−95 to +73) | 0 / 1 / 31 |
| DSC | 31 / 33 | 48.4% (36.6–60.4) | −11 (−95 to +73) | 0 / 1 / 31 |
| M3C | 33 / 31 | 51.6% (39.6–63.4) | +11 (−73 to +95) | 1 / 0 / 31 |
| **all** | **192 / 192** | **50.0% (45.0–55.0)** | **0 (−35 to +35)** | 2 / 2 / 188 |

The four one-sided heads-up deals cancel: MKC 788203 and M3C 788523 to RU179,
OTC 788323 and DSC 788402 to RU174. strength48's six all split this round.

## The suite

`boteval strength --no-games` on `426d4d1e4` against the RU174 pin gives **2861 / 3048**,
against the pin's 2853. That's +8: targeting 120 against 119, choice 89 against 88, and
judged 2434 against 2428. There are **0 new misses**. Combat 100, mana 76 and multiplayer 42
are equal. 187 misses are known (strength48: 186). The suite grew from 3038 to 3048
positions in the span.

## Not run

The #7943 pile-on pressure set (pile4's lane).

## Games tally

The runs wrote 16 new files under [`games-tally/`](games-tally/): four four-seat
strength runs of 144 games and twelve heads-up arena runs of 32. That is 960 games.

## Tests

Full `go test ./...` ran on develop `426d4d1e4` in a clean worktree of that commit with
no pin (`GOTOOLCHAIN=go1.27.5 go test -p 2 -timeout 60m ./...`), after the games:
101 packages ok, exit 0. This round adds no tests, so `-count=20` doesn't apply.

## Method

- `scripts/pin-heuristic.sh 27e34fd38` ran in a worktree of `426d4d1e4`. The pin compiled unchanged and wasn't committed.
- Decks came from the `work/s82-cards` dump, with its 35 `reversible_card` printings flattened to their front face. All six tables loaded (41,729 cards).
- The box has 4 cores and 15 GB. Heads-up ran first, four at a time, then four-seat, four processes at once, then the suite beside the full `go test`.

## Reading with strength39–48

- strength39 (145–147 against 144): −7, heads-up 0
- strength40 (149 against 148): 0, heads-up 0
- strength41 (150 against 149): −10, heads-up +2
- strength42 (151–152 against 150): +5, heads-up +2
- strength43 (153–154 against 152): +8, heads-up 0
- strength44 (155–156 against 154): 0, heads-up 0
- strength45 (159–162 against 158): +5, heads-up −2
- strength46 (163–166 against 162): −2, heads-up +5
- strength47 (167–170 against 166): +6, heads-up −2
- strength48 (171–174 against 170): +4, heads-up 0
- **strength49 (175–179 against 174): +8 (−20 to +37), heads-up 0 (−35 to +35)**

Roll-ups 180 and later are strength50's span.
