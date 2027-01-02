# #3615 strength61: roll-ups 214–216 against roll-up 213

This is a measurement only, with no code changes. Develop at `bf29be9102` (roll-up 216, #10456)
is measured against the heuristic pinned at roll-up 213 (`1b352166f3`, #10446). Roll-up 216 was
still develop's head when the run started; no roll-up 217 had merged.
The span is roll-ups 214 (#10454: data204-1, bot396-1, data203-1, data203-2), 215 (#10455:
bot395-1, data204-2, trig207-1) and 216 (trig207-2). Together they change 36 files under
`server/internal/aiseat`, not counting `pinned/` (+1,028 / −16). 19 of those are heuristic and
rules files, not counting tests and testdata (+422 / −15): RU214 +122 / −2, RU215 +300 / −13,
RU216 none (it touches only cards, `game` and ADR 0018).
Run on 2027-01-02 UTC, 04:02–05:02.

**Result: no strength regression, and no latency cliff.** Four-seat games are 240 / 240, 0 Elo
(−31 to +31). Heads-up is 240 / 240, 0 Elo (−31 to +31). The suite is +2 with 0 new misses.
There were **no stalls, draws or crashes** in 960 games, all 24 jobs exited 0, and the heads-up
games had 0 rejected moves and 0 fallbacks. Nothing needed a bisect.

**Every deal split, in both formats.** All 240 four-seat deals and all 240 heads-up deals were won
by the current build in one seating and by the pin in the other (strength60 had one one-sided
four-seat deal each way). On the curated decks the span's switches changed no winner: their
windows (Falkenrath Noble beside pending Nightblade drains, Vraska −2 targets, retargeted
removal, doomed-creature exile salvage, fogs reading stack damage, flash shields) rarely or never
open there.

## Four-seat: three curated tables, 480 games

strength57–60's commands and deals: `boteval strength --no-suite --no-tally --parallel 1
--tables <one curated table> --seeds 20` at `--seed` 1000, 1020, 1040 and 1060. That is 12 jobs
of 40 games, run with `GOMAXPROCS=1 GOMEMLIMIT=3000MiB`, four at a time on 4 cores. A job took
11–19 minutes.

| table | RU216 / RU213 | share (Wilson 95%) | Elo (95%) | pairs (RU216 both / RU213 both / split) |
|---|---|---|---|---|
| mono-red-aggro, simic-ramp, esper-control, mono-black-aristocrats | 80 / 80 | 50.0% (42.3–57.7) | 0 (−54 to +54) | 0 / 0 / 80 |
| mono-green-stompy, mono-white-weenie, boros-voltron, wubrg-dragons | 80 / 80 | 50.0% (42.3–57.7) | 0 (−54 to +54) | 0 / 0 / 80 |
| mono-blue-artifacts, izzet-spellslinger, orzhov-aristocrats, gruul-counters | 80 / 80 | 50.0% (42.3–57.7) | 0 (−54 to +54) | 0 / 0 / 80 |
| **all** | **240 / 240** | **50.0% (45.5–54.5)** | **0 (−31 to +31)** | 0 / 0 / 240 |

Games averaged 10.7 turns and 21.5 s (table means 24.4 s, 17.1 s and 22.8 s). The slowest game
was 59.4 s: table 3, seed 1011, 14 turns, in both seatings. That is the deal strength60 replayed
(76 s there under load, 63 s alone); it is long, not slower.

## Heads-up: six lineups, 480 games

`boteval arena --no-tally --seats heuristic,heuristic-pinned --decks <lineup> --games 40
--lockstep --rotate --starting-life 40 --turn-budget 60 --block-grace 0 --seed
1210000+100·lineup`, then the same with the seats swapped on the same seeds, `GOMAXPROCS=1`, four
at a time. Every game ended with a winner.

| lineup | RU216 / RU213 | share (Wilson 95%) | Elo (95%) | pairs |
|---|---|---|---|---|
| each of mono-red-aggro / simic-ramp, esper-control / mono-black-aristocrats, mono-green-stompy / mono-white-weenie, boros-voltron / wubrg-dragons, mono-blue-artifacts / izzet-spellslinger, orzhov-aristocrats / gruul-counters | 40 / 40 | 50.0% (39.3–60.7) | 0 (−76 to +76) | 0 / 0 / 40 |
| **all** | **240 / 240** | **50.0% (45.5–54.5)** | **0 (−31 to +31)** | 0 / 0 / 240 |

Games averaged 9.9 turns and 5.4 s.

## Latency

- **Per decision (heads-up, per job):** p99 5.1–29.5 ms for the current heuristic and 5.5–27.9 ms
  for the pin; p50 is a few µs (a few hundred µs on the lineups with long priority windows).
  The largest single decisions were 789 ms (current) and 1.18 s (pin), both on
  boros-voltron / wubrg-dragons seed 1210338, held by wubrg-dragons in each seating, and 800 ms
  / 426 ms on mono-blue-artifacts / izzet-spellslinger seed 1210422, held by izzet-spellslinger.
  Both policies hit them on the same deal and deck, so it is a board, not a policy. **Replayed
  alone, side by side with a roll-up 213 build** (its pin is itself): 1210338 gave 663 ms at
  RU213 and 889 ms at RU216, 1210422 887 ms and 635 ms, with the same games (winner, turns).
  So these are not new in the span.
- **The known #9062 cliff is unchanged:** mono-red-aggro / simic-ramp seed 1210004 took 132.6 s
  and 131.6 s for 11 turns (strength60: 165 s and 162 s under load, 2m26s alone). Every other
  heads-up game took under 18 s. Its decision maxes stay small (310 ms and 251 ms); the time is
  in legal enumeration's auto-tapper path, as strength58 profiled.

## The suite

`boteval strength --no-games`, run from `server/`: **2913 / 3097 against the pin's 2911**, +2
(choice +1, judged +1), **0 new misses**. The suite grew by one position since roll-up 213 (bot395-1
added judged156's). All 184 misses are known (strength60 had 185: bot395-1 deleted one known-miss
file when its fix made the position pass), and the pin passes none of them. Combat, targeting,
mana, multiplayer and choice are at 100% for the current build; the pin drops one choice position.

## Setup

- `scripts/pin-heuristic.sh 1b352166f3` compiled unchanged on top of roll-up 216. The pin isn't
  committed.
- Decks came from the `work/s82-cards` dump, with its 35 `reversible_card` printings flattened to
  the front face and its name.
- Stats: Wilson score intervals; Elo = 400·log10(p/(1−p)), with the interval's ends mapped the
  same way.
- Not run: the full `go test ./...`. This branch holds this document only.

Roll-ups 217 and later are strength62's span. Its pin can stay at `1b352166f3` or move to
`bf29be9102`.
