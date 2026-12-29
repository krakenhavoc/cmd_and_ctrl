# #3615 strength42: roll-up 152 against roll-up 150

Measurement only: no code changes. Develop at `0f3e78b848` (roll-up 152, #10029)
is measured against the heuristic pinned at roll-up 150 (`9c5cdc3a52`, #9998).
The span is two roll-ups, 151 (#10006) and 152 (#10029): 51 files under
`aiseat/`. strength41 measured roll-up 150 against 149, so this round starts where
it stopped. Run on 2026-12-29 UTC, 03:36–05:10.

**Result: no regression, so nothing was bisected.** Four-seat games are 292 / 284,
+5 Elo (−24 to +33). Heads-up is 193 / 191, +2 Elo (−33 to +37). Both intervals
cover 50%. The suite is +1 with 0 new misses. There were no stalls, no draws and
no crashes in 960 games.

## Four-seat (multiplayer): six precon tables, 576 games

strength40's method and seed counts: `boteval strength --tables precon --no-suite
--parallel 1 --seeds 12`, four processes at `--seed` 790880, 790892, 790904 and
790916. These are the deals strength39–41 used (790880–790927), each one played in
both seatings. Every process had `GOMAXPROCS=1` and `GOMEMLIMIT=3000MiB`. All four
ran to the end (1h5m–1h11m each), so nothing was replayed. There were 0 stalls and
0 draws. The mean winning turn was 12.2 for both builds.

| deals | RU152 / RU150 | share (Wilson 95%) | Elo (95%) | pairs (RU152 both / RU150 both / split) |
|---|---|---|---|---|
| 790880–790891 | 71 / 73 | 49.3% (41.3–57.4) | −5 (−61 to +52) | 0 / 1 / 71 |
| 790892–790903 | 72 / 72 | 50.0% (41.9–58.1) | 0 (−56 to +56) | 1 / 1 / 70 |
| 790904–790915 | 76 / 68 | 52.8% (44.7–60.8) | +19 (−37 to +76) | 4 / 0 / 68 |
| 790916–790927 | 73 / 71 | 50.7% (42.6–58.7) | +5 (−52 to +61) | 1 / 0 / 71 |
| **all** | **292 / 284** | **50.7% (46.6–54.8)** | **+5 (−24 to +33)** | 6 / 2 / 280 |

By table, 96 games each. No table is significant.

| table | RU152 / RU150 | share (Wilson 95%) | Elo (95%) | one-sided (RU152 / RU150) |
|---|---|---|---|---|
| BLC | 49 / 47 | 51.0% (41.2–60.8) | +7 (−62 to +76) | 1 / 0 |
| LCC | 48 / 48 | 50.0% (40.2–59.8) | 0 (−69 to +69) | 1 / 1 |
| MKC | 48 / 48 | 50.0% (40.2–59.8) | 0 (−69 to +69) | 0 / 0 |
| OTC | 51 / 45 | 53.1% (43.2–62.8) | +22 (−47 to +91) | 4 / 1 |
| DSC | 48 / 48 | 50.0% (40.2–59.8) | 0 (−69 to +69) | 0 / 0 |
| M3C | 48 / 48 | 50.0% (40.2–59.8) | 0 (−69 to +69) | 0 / 0 |

280 of 288 deals split by seat order. The eight that went to one build in both
seatings: BLC 790915, LCC 790922, OTC 790896, 790904, 790910 and 790914 to RU152;
LCC 790890 and OTC 790895 to RU150. That is 6 to 2 (sign test p = 0.29).

**DSC**, which strength41 asked to watch (43 / 53 against RU149, one-sided 4 to 9),
is 48 / 48 here with no one-sided deal. **BLC** is 49 / 47, one-sided 1 to 0.

## Heads-up: 384 games

strength23–41's setup with the same deals:
- `boteval arena --seats heuristic,heuristic-pinned`, then the same with the seats swapped.
- Six two-deck lineups: `blc-animated-army`/`blc-family-matters`, `lcc-blood-rites`/`lcc-explorers-of-the-deep`, `mkc-blame-game`/`mkc-deep-clue-sea`, `otc-most-wanted`/`otc-desert-bloom`, `dsc-endless-punishment`/`dsc-miracle-worker` and `m3c-tricky-terrain`/`m3c-graveyard-overdrive`.
- Deals 788000 + 100·lineup + 0–31, lockstep, 40 life, turn budget 60, `--block-grace 0`, `GOMAXPROCS=1`, two at a time beside the full test run.

Every game was decided, with 0 stalls. The mean winning turn was 10.1 for RU152 and
10.0 for RU150.

| lineup | RU152 / RU150 | share (Wilson 95%) | Elo (95%) | pairs (RU152 both / RU150 both / split) |
|---|---|---|---|---|
| BLC | 31 / 33 | 48.4% (36.6–60.4) | −11 (−95 to +73) | 0 / 1 / 31 |
| LCC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| MKC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| OTC | 34 / 30 | 53.1% (41.1–64.8) | +22 (−63 to +106) | 2 / 0 / 30 |
| DSC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| M3C | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| **all** | **193 / 191** | **50.3% (45.3–55.2)** | **+2 (−33 to +37)** | 2 / 1 / 189 |

The one-sided deals are BLC 788013 (RU150) and OTC 788322 and 788323 (RU152).

## The suite

`boteval strength --no-games` on `0f3e78b848` against the RU150 pin: **2815 / 3003**,
against the pin's 2814 (+1, in choice: 88 against 87), with **0 new misses**.
Combat 100, targeting 118, mana 76, multiplayer 42 and judged 2391 are equal.
188 misses are known.

## Not run

The #7943 pile-on pressure set (pile3 measured it this round on its own branch).

## Games tally

The runs wrote 16 new files under [`games-tally/`](games-tally/): four strength
runs of 144 (576 games) and twelve heads-up arena runs of 32 (384 games), 960 games
in all.

## Method

- `scripts/pin-heuristic.sh 9c5cdc3a5` ran in a checkout of `0f3e78b848`. It compiled unchanged and was not committed.
- Decks came from the `work/s82-cards` dump, with its 35 `reversible_card` printings flattened to their front face. All six tables loaded on both builds.
- The box has 4 cores and 15 GB. Strength ran first, four processes at once. Heads-up ran next, two at a time, beside the suite and the full `go test ./...` on develop.

## Reading with strength28–41

Measured four-seat Elo for each span (strength38's report lists the earlier ones):
- strength38 (142–144 and the PRs around them, against 141): −2, heads-up 0
- strength39 (145–147 against 144): −7, heads-up 0; 148 against 144 on half the deals: 0, heads-up 0
- strength40 (149 against 148): 0, heads-up 0
- strength41 (150 against 149): −10, heads-up +2
- **strength42 (151–152 against 150): +5 (−24 to +33), heads-up +2 (−33 to +37)**
