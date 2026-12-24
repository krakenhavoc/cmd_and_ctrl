# Combat grants past their window (#7761)

`Config.CombatGrantWindows` (`combat_grant_window.go`; off =
`heuristic-without:CombatGrantWindows`). A change until end of turn on the
bot's own creature in combat is priced as `redundantGrant` (below passing),
not at `CombatGrant`, when everything it grants is past its window: haste or
vigilance on a creature already attacking, reach in combat, evasion on a
blocker or once blockers are declared.

Found by data62 (#3615 round 11): 80 all-heuristic games on develop
`d48e9d78a`. Otepec Huntmaster tapped to give the attacking Wrathful Raptors
haste (seed 7930702, rounds 7 and 8), and Higure paid {2} to make itself
unblockable while blocking (seed 7930306, round 13). That is 3 windows in
80 games.

## Replays

| window | develop | branch |
|---|---|---|
| 7930702 round 7, own declare attackers | Huntmaster haste at Wrathful Raptors, +0.20 (`spare mana in combat`) | pass |
| 7930306 round 13, opponent's declare blockers | Higure can't be blocked at Higure, +0.20 | pass |

## Head to head

Two-seat Commander duels at 40 life against the switch off, lockstep,
`--block-grace 0`, `GOMAXPROCS=1`, turn budget 40. Each deal was played on both
deck orders and in both seatings: otc-grand-larceny vs lcc-ahoy-mateys (seeds
7940000–023) and mono-blue-artifacts vs dimir-ninjas (seeds 7941000–023).

| games | decided | on wins | share | 95% CI | Elo | deal pairs on / off / split |
|---:|---:|---:|---:|---|---:|---|
| 192 | 192 | 96 | 50.0% | 43.0–57.0% | 0 | 23 / 23 / 50 |

There were 0 stalls. The windows are rare (3 in 80 games), so the games can't
show a strength change. The fix removes a clearly wrong decision.

## Strength

`boteval strength --seeds 8` (curated) against the pin (`7f9090ce8b6f`):

| build | wins | share | 95% CI | Elo | pairs current / baseline / split | suite |
|---|---:|---:|---|---:|---|---|
| develop `8a3b27767` | 32 / 48 | 66.7% | 52.5–78.3% | +120 | 12 / 4 / 8 | 2342 / 2751 |
| branch | 32 / 48 | 66.7% | 52.5–78.3% | +120 | 12 / 4 / 8 | 2342 / 2751 |

Every game had the same winner on the same turn, and the suite had no new
misses.

Decks come from the `work/s82-cards` dump, with its 35 `reversible_card`
printings flattened.
