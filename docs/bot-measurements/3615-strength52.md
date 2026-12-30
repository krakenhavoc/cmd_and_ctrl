# #3615 strength52: roll-ups 190–192 against roll-up 189

This is a measurement only, with no code changes. Develop at `95d501042` (roll-up 192, #10305)
is measured against the heuristic pinned at roll-up 189 (`3c248f5fd`, #10288).
The span is roll-ups 190 (#10292), 191 (#10295) and 192. Together they change 62 files under
`server/internal/aiseat`, not counting `pinned/` (+1,979 / −116), much of it tests.
Run on 2026-12-30 UTC, 16:37–19:42.

**Result: no strength regression.** Four-seat games are 288 / 288, 0 Elo (−28 to +28).
Heads-up is 192 / 192, 0 Elo (−35 to +35). The suite is +2 with 0 new misses. There were
**no stalls, crashes or draws** in 960 games. Nothing in 190–192 needed a bisect.

**Every deal split, in both formats.** All 288 four-seat deals and all 192 heads-up deals were
won by the current build in one seating and by the pin in the other. Not one deal went to one
build in both seatings (strength51 had 10 four-seat deals and 1 heads-up deal do that). On these
decks the span's changes almost never change who wins.

## Four-seat (multiplayer): six precon tables, 576 games

These are strength39–51's deals, 790880–790927, each one played in both seatings, with
`boteval strength --no-suite --parallel 1`, `GOMAXPROCS=1` and `GOMEMLIMIT=3000MiB` each, one
`--tables` lineup (that precon table's four decks) per job, four jobs at a time, each wrapped in
`timeout 25m`.

On this box a 24-game job ran 17–25 minutes, against strength51's 7.5–12.5, so the jobs were
split to stay under 25 minutes. LCC, MKC and OTC at `--seed 790880` ran as 24-game jobs of
`--seeds 12` (17m04s–20m24s). Everything else ran as 8-game jobs of `--seeds 4` at `--seed`
790880, 790884, 790888 and so on up to 790924, 63 jobs (4m36s–9m21s). The deal seed is `--seed`
plus the deal index, and the turn order rotates by the deal index mod 4, so a 4-deal job starting
at a multiple of 4 plays exactly the games a 12-deal job does. There were 0 stalls and 0 draws.
The mean winning turn was 12.1.

| deals | RU192 / RU189 | share (Wilson 95%) | Elo (95%) | pairs (RU192 both / RU189 both / split) |
|---|---|---|---|---|
| 790880–790891 | 72 / 72 | 50.0% (41.9–58.1) | 0 (−56 to +56) | 0 / 0 / 72 |
| 790892–790903 | 72 / 72 | 50.0% (41.9–58.1) | 0 (−56 to +56) | 0 / 0 / 72 |
| 790904–790915 | 72 / 72 | 50.0% (41.9–58.1) | 0 (−56 to +56) | 0 / 0 / 72 |
| 790916–790927 | 72 / 72 | 50.0% (41.9–58.1) | 0 (−56 to +56) | 0 / 0 / 72 |
| **all** | **288 / 288** | **50.0% (45.9–54.1)** | **0 (−28 to +28)** | 0 / 0 / 288 |

By table, 96 games each: every table is 48 / 48, 50.0% (40.2–59.8), 0 Elo (−69 to +69), with
no one-sided deal.

## Heads-up: 384 games

strength23–51's setup, with the same deals:
- `boteval arena --seats heuristic,heuristic-pinned`, then the same with the seats swapped.
- Six two-deck lineups: `blc-animated-army`/`blc-family-matters`, `lcc-blood-rites`/`lcc-explorers-of-the-deep`, `mkc-blame-game`/`mkc-deep-clue-sea`, `otc-most-wanted`/`otc-desert-bloom`, `dsc-endless-punishment`/`dsc-miracle-worker` and `m3c-tricky-terrain`/`m3c-graveyard-overdrive`.
- Deals 788000 + 100·lineup + 0–31, `--games 32 --lockstep --starting-life 40 --turn-budget 60 --block-grace 0`, `GOMAXPROCS=1`, four at a time (16:37–16:52).

Every game was decided, 0 stalls. The mean winning turn was 10.1.

| lineup | RU192 / RU189 | share (Wilson 95%) | Elo (95%) | pairs (RU192 both / RU189 both / split) |
|---|---|---|---|---|
| BLC, LCC, MKC, OTC, DSC, M3C (each) | 32 / 32 | 50.0% (38.1–61.9) | 0 (−84 to +84) | 0 / 0 / 32 |
| **all** | **192 / 192** | **50.0% (45.0–55.0)** | **0 (−35 to +35)** | 0 / 0 / 192 |

Strength51's one one-sided deal, M3C 788518, split this time.

## The suite

`boteval strength --no-games` on `95d501042` against the RU189 pin gives **2882 / 3068**,
against the pin's 2880. That's +2: choice 90 against 89, and judged 2452 against 2451. There are
**0 new misses**, and the pin passes none of the 186 positions the current heuristic misses.
Combat 100, targeting 121, mana 77 and multiplayer 42 are equal. 186 misses are known
(strength51: 186). The suite grew from 3066 to 3068 positions in the span.

## Roll-ups 193–194: suite and heads-up only

Roll-ups 193 (#10308) and 194 (#10314) merged while the four-seat games ran. Develop at
`66850eb96` (roll-up 194) got the cheap half of the method, against the same RU189 pin, after
the RU192 runs (19:06–19:42, three jobs at a time beside the full `go test`):

- **Suite: 2884 / 3071 against the pin's 2880 (+4), 0 new misses.** Choice 90 against 89 and judged 2454 against 2451; combat, targeting, mana and multiplayer are equal. 187 misses are known, and the pin passes none of them. The suite grew by 3 positions after roll-up 192.
- **Heads-up: 192 / 192, 0 Elo (−35 to +35), 0 stalls**, on the same 384 deals and seatings. Every deal split again. Every game has the same winner as on RU192, and 379 of 384 end on the same turn too.

The four-seat games for 193–194 weren't run here: on this box they take about 2.5 hours. They
are strength53's.

## Not run

The #7943 pile-on pressure set (pile4's lane), and four-seat games for roll-ups 193–194.

## Games tally

The runs wrote 90 new files under [`games-tally/`](games-tally/): on RU192, 66 four-seat
strength runs (three of 24 games and 63 of 8) and twelve heads-up arena runs of 32, all 960
games; on RU194, twelve heads-up arena runs of 32, 384 games.

## Tests

Full `go test ./...` ran on develop `95d501042` in a clean worktree of that commit with no pin
(`GOTOOLCHAIN=go1.27.5 go test -p 2 -timeout 60m ./...`): 101 packages ok, exit 0 (18:56–20:01). The branch also passes `docsguard` and `cmd/boteval`. This round adds no tests,
so `-count=20` doesn't apply.

## Method

- `scripts/pin-heuristic.sh 3c248f5fd` ran in a worktree of `95d501042`. The pin compiled unchanged and wasn't committed.
- Decks came from the `work/s82-cards` dump, with its 35 `reversible_card` printings flattened to their front face. All six tables loaded (41,729 cards).
- The box has 4 cores and 15 GB. Heads-up ran first, four at a time, then four-seat, four jobs at once, then the suite (45 s), then the full `go test`.
- Each four-seat job holds about 2.9 GB once the dump is loaded, close to its 3000 MiB `GOMEMLIMIT`, which may be why the games ran slower than in strength51. Lockstep results don't depend on it.
- The first four-seat queue held 24-game jobs. It was stopped once it was clear they would run past 25 minutes, and the rest was queued as 8-game jobs. BLC at `--seed 790880` had already started as a 24-game job and was stopped by its `timeout 25m` during its last game (deal 790891, chairs swapped), so it wrote no JSON and no tally file. It was rerun in full as three 8-game jobs, and only the rerun is counted. Its 23 finished games match the rerun's, winner and turn, so the lockstep games replay exactly.

## Reading with strength39–51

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
- strength49 (175–179 against 174): +8, heads-up 0
- strength50 (180–183 against 179): −6, heads-up 0
- strength51 (184–189 against 183): +5, heads-up −2
- **strength52 (190–192 against 189): 0 (−28 to +28), heads-up 0 (−35 to +35)**

Roll-ups 193 and later are strength53's span, for the four-seat games at least. Its pin can stay `3c248f5fd`, or move to `95d501042`.
