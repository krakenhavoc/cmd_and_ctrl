# #3615 strength48: roll-ups 171–174 against roll-up 170

This is a measurement only, with no code changes. Develop at `27e34fd38` (roll-up 174, #10187)
is measured against the heuristic pinned at roll-up 170 (`6a22a272c`, #10164).
The span is roll-ups 171 (#10168), 172 (#10181), 173 (#10186) and 174.
Together they change 129 files under `server/internal/aiseat` (+5,247 / −84).
Run on 2026-12-30 UTC, 00:35–02:05. Roll-up 175 (#10188) was still open and isn't in the span.

**Result: no strength regression.** Four-seat games are 290 / 284, +4 Elo (−25 to +32).
Heads-up is 192 / 192, 0 Elo (−35 to +35). The suite is +10 with 0 new misses. There were
no stalls or crashes in 960 games. There were **two draws**, both at the OTC table, and
both are #10182's false CR 104.4b loop draw over Moraug's extra combats (roll-up 170's
loop detector, still unchanged on develop). One of them, 790918, is a deal that didn't draw
in strength47, so #10182 now has a second seed. Nothing in 171–174 needed a bisect.

## Four-seat (multiplayer): six precon tables, 576 games

These are strength39–47's deals, 790880–790927, each one played in both
seatings, with `boteval strength --tables precon --no-suite --parallel 1
--seeds 12` at `--seed` 790880, 790892, 790904 and 790916, four processes at
once. Every process had `GOMAXPROCS=1` and `GOMEMLIMIT=3000MiB`, and all four
ran to the end. There were 0 stalls and 2 draws. The mean winning turn was 12.2.
The shares are over the 574 decided games.

| deals | RU174 / RU170 | share (Wilson 95%) | Elo (95%) | pairs (RU174 both / RU170 both / split) |
|---|---|---|---|---|
| 790880–790891 | 75 / 68 | 52.4% (44.3–60.5) | +17 (−40 to +74) | 5 / 2 / 64, 1 drawn |
| 790892–790903 | 72 / 72 | 50.0% (41.9–58.1) | 0 (−56 to +56) | 4 / 4 / 64 |
| 790904–790915 | 71 / 73 | 49.3% (41.3–57.4) | −5 (−61 to +52) | 0 / 1 / 71 |
| 790916–790927 | 72 / 71 | 50.3% (42.3–58.4) | +2 (−54 to +59) | 3 / 3 / 65, 1 drawn |
| **all** | **290 / 284** | **50.5% (46.4–54.6)** | **+4 (−25 to +32)** | 12 / 10 / 264, 2 drawn |

By table, 96 games each. No table is significant.

| table | RU174 / RU170 | share (Wilson 95%) | Elo (95%) | one-sided (RU174 / RU170) |
|---|---|---|---|---|
| BLC | 46 / 50 | 47.9% (38.2–57.8) | −14 (−84 to +55) | 0 / 2 |
| LCC | 49 / 47 | 51.0% (41.2–60.8) | +7 (−62 to +76) | 1 / 0 |
| MKC | 47 / 49 | 49.0% (39.2–58.8) | −7 (−76 to +62) | 0 / 1 |
| OTC | 51 / 43 (2 draws) | 54.3% (44.2–64.0) | +30 (−40 to +100) | 7 / 4 |
| DSC | 49 / 47 | 51.0% (41.2–60.8) | +7 (−62 to +76) | 2 / 1 |
| M3C | 48 / 48 | 50.0% (40.2–59.8) | 0 (−69 to +69) | 2 / 2 |

The 22 deals that went to one build in both seatings:
- RU174 (12): OTC 790887, 790889, 790892, 790894, 790896, 790916, 790922; DSC 790880, 790916; M3C 790882, 790902; LCC 790889.
- RU170 (10): OTC 790880, 790881, 790900, 790910; BLC 790896, 790924; M3C 790899, 790926; MKC 790900; DSC 790925.

That's 22 against strength47's 29 and strength46's 8. OTC is again the most
one-sided table (11 of its 48 deals, 7 to 4). OTC 790894 went to the pin in strength47
and to the current build now, so OTC deals keep flipping with small changes. BLC's two
one-sided deals both went to RU170 and BLC is the lowest table at 46 / 50, inside noise.

## The draws: #10182 on two OTC deals

Both draws are at the OTC table, and both name Moraug, Fury of Akoum (`otc-desert-bloom`):

- **790890, swapped** (desert-bloom on a current seat), turn 12. This is strength47's deal.
  In strength47 it drew in both seatings; here the other seating is won by RU174 at turn 16.
- **790918, unswapped** (desert-bloom on a pinned seat), turn 20. It didn't draw in
  strength47. Replayed on its own with the strength run's seating and rotation
  (`boteval arena --seats heuristic,heuristic-pinned,heuristic,heuristic-pinned
  --decks otc-most-wanted,otc-desert-bloom,otc-grand-larceny,otc-quick-draw --rotate
  --games 3 --seed 790916 --lockstep --turn-budget 60 --block-grace 0 --max-think 10m --wall 10m`),
  game 3 is the same draw: `cause: mandatory_loop`, "seq 4576: controls a loop of mandatory
  actions with no way to stop: Moraug, Fury of Akoum; if it comes round once more, the game
  is a draw (CR 104.4b)". Games 1 and 2 match the strength run's results.

The loop detector is unchanged since roll-up 170, so this is #10182's cause, not a regression
in 171–174: the new seed comes from different play earlier in the game that reaches the same
Moraug extra-combat turn. #10182 is eng10's lane (loop-detector files), so this round
changes no engine code; the seed is posted on #10182.

## Heads-up: 384 games

This is strength23–47's setup, with the same deals:
- `boteval arena --seats heuristic,heuristic-pinned`, then the same with the seats swapped.
- Six two-deck lineups: `blc-animated-army`/`blc-family-matters`, `lcc-blood-rites`/`lcc-explorers-of-the-deep`, `mkc-blame-game`/`mkc-deep-clue-sea`, `otc-most-wanted`/`otc-desert-bloom`, `dsc-endless-punishment`/`dsc-miracle-worker` and `m3c-tricky-terrain`/`m3c-graveyard-overdrive`.
- Deals 788000 + 100·lineup + 0–31, `--games 32 --lockstep --starting-life 40 --turn-budget 60 --block-grace 0`, `GOMAXPROCS=1`, four at a time, run before the four-seat games.

Every game was decided, 0 stalls. The mean winning turn was 10.2.

| lineup | RU174 / RU170 | share (Wilson 95%) | Elo (95%) | pairs (RU174 both / RU170 both / split) |
|---|---|---|---|---|
| BLC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| LCC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| MKC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 2 / 2 / 28 |
| OTC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 1 / 1 / 30 |
| DSC | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| M3C | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| **all** | **192 / 192** | **50.0% (45.0–55.0)** | **0 (−35 to +35)** | 3 / 3 / 186 |

The six one-sided heads-up deals cancel: MKC 788218 and 788220 and OTC 788303 to RU174,
MKC 788224 and 788225 and OTC 788304 to RU170. strength47's one (M3C 788530) splits this round.

## The suite

`boteval strength --no-games` on `27e34fd38` against the RU170 pin gives **2852 / 3038**,
against the pin's 2842. That's +10: targeting 119 against 118, choice 89 against 87, and
judged 2426 against 2419. There are **0 new misses**. Combat 100, mana 76 and multiplayer 42
are equal. 186 misses are known (strength47: 187). The suite grew from 3028 to 3038
positions in the span.

## Not run

The #7943 pile-on pressure set (pile4's lane).

## Games tally

The runs wrote 16 new files under [`games-tally/`](games-tally/): four four-seat
strength runs of 144 games and twelve heads-up arena runs of 32. That is 960 games.
The replay ran with `--no-tally`.

## Tests

Full `go test ./...` ran on develop `27e34fd38` in a clean worktree of that commit with
no pin (`GOTOOLCHAIN=go1.27.5 go test -p 2 -timeout 60m ./...`), after the games:
101 packages ok, exit 0. This round adds no tests, so `-count=20` doesn't apply.

## Method

- `scripts/pin-heuristic.sh 6a22a272c` ran in a worktree of `27e34fd38`. The pin compiled unchanged and wasn't committed.
- Decks came from the `work/s82-cards` dump, with its 35 `reversible_card` printings flattened to their front face. All six tables loaded (41,729 cards).
- The box has 4 cores and 15 GB. Heads-up ran first, four at a time, then four-seat, four processes at once. A suite run started beside the four-seat games was killed for memory and rerun after them; no game process was killed.

## Reading with strength39–47

- strength39 (145–147 against 144): −7, heads-up 0
- strength40 (149 against 148): 0, heads-up 0
- strength41 (150 against 149): −10, heads-up +2
- strength42 (151–152 against 150): +5, heads-up +2
- strength43 (153–154 against 152): +8, heads-up 0
- strength44 (155–156 against 154): 0, heads-up 0
- strength45 (159–162 against 158): +5, heads-up −2
- strength46 (163–166 against 162): −2, heads-up +5
- strength47 (167–170 against 166): +6, heads-up −2
- **strength48 (171–174 against 170): +4 (−25 to +32), heads-up 0 (−35 to +35)**

Roll-ups 175 and later are strength49's span.
