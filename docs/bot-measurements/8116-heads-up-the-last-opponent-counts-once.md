# Heads-up, the last opponent counts once (#8116, S75)

What changed: [the entry](../bot/8116-heads-up-the-last-opponent-counts-once.md).
`Config.CountLastOpponentOnce` (on, `score.go`); off is
`heuristic-without:CountLastOpponentOnce`. Measured by heads1 on
`feat/bot-r11-heads1-1` (`8979c908d`) over develop `f517d34bb` (roll-up 102),
2026-12-26 UTC. Decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened; lockstep, rotation, every deal in both
seatings, turn budget 60, `GOMAXPROCS=1 --parallel 1`, Wilson 95%.

## Strength against develop (576 games)

`scripts/pin-heuristic.sh f517d34bb` in a scratch worktree, so the pin is
develop and the only difference between the sides is this change. That makes
this run the four-seat head to head as well. Six precon tables, deals
786000–786047, four processes of `boteval strength --tables precon --no-suite
--parallel 1 --seeds 12` at `--seed` 786000, 786012, 786024 and 786036.

| table | games | with | develop | share | 95% CI |
|---|---:|---:|---:|---:|---|
| BLC | 96 | 49 | 47 | 51.0% | 41.2–60.8% |
| LCC | 96 | 49 | 47 | 51.0% | 41.2–60.8% |
| MKC | 96 | 48 | 48 | 50.0% | 40.2–59.8% |
| OTC | 96 | 50 | 46 | 52.1% | 42.2–61.8% |
| DSC | 96 | 47 | 49 | 49.0% | 39.2–58.8% |
| M3C | 96 | 48 | 48 | 50.0% | 40.2–59.8% |
| **all** | 576 | **291** | 285 | **50.5%** | **46.4–54.6%**, Elo +4 (−25 to +32) |

0 stalls, 0 draws. Deals the same policy won in both seatings: 5 of 288 (4
with the switch, 1 without); the other 283 split. At four seats the switch
only acts once two seats are left, and by then the game is mostly decided.

## Heads-up (384 games)

Six two-seat lineups, two decks from each precon set, the switch on against
`heuristic-without:CountLastOpponentOnce`, deals 787000–787031: `boteval
strength --tables "<lineups>" --no-suite --parallel 1 --seeds 16 --baseline
heuristic-without:CountLastOpponentOnce` at `--seed` 787000 and 787016.

| lineup | games | on | off | share | 95% CI |
|---|---:|---:|---:|---:|---|
| blc-animated-army, blc-family-matters | 64 | 32 | 32 | 50.0% | 38.1–61.9% |
| lcc-blood-rites, lcc-veloci-ramp-tor | 64 | 37 | 27 | 57.8% | 45.6–69.1% |
| mkc-deadly-disguise, mkc-blame-game | 64 | 31 | 33 | 48.4% | 36.6–60.4% |
| otc-grand-larceny, otc-most-wanted | 64 | 32 | 32 | 50.0% | 38.1–61.9% |
| dsc-miracle-worker, dsc-death-toll | 64 | 33 | 31 | 51.6% | 39.6–63.4% |
| m3c-creative-energy, m3c-eldrazi-incursion | 64 | 34 | 30 | 53.1% | 41.1–64.8% |
| **all** | 384 | **199** | 185 | **51.8%** | **46.8–56.8%**, Elo +13 (−22 to +47) |

0 stalls, 0 draws. Deals the same policy won in both seatings: 15 of 192 (11
on, 4 off). Mean turn of a win 10.1 on, 9.9 off.

## The strength suite

`boteval strength --no-games` on the same build: 2689 of 2894 with the
switch, 2687 for develop's pin; 0 new misses, and no position the pin passes
is missed. `judged-250e3fda-1518-s3` (9900300 round 9) is new and passes
only with the switch. `go test ./internal/aiseat/suite/...` passes.

## What the games cannot show

Neither run tells the switch from noise: both intervals hold 50%. The
change removes a clearly wrong decision (a wipe of the bot's own bigger
board while ahead) and loses nothing measurable, which is the bar for
keeping it. A heads-up move that does the same for both players now nets
zero, where it was a loss; the games do not show whether that matters.
