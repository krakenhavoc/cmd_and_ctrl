# A held Fog its colours can't pay (#7801)

`Config.HeldFogPaysColors` (`block_fog.go`; off =
`heuristic-without:HeldFogPaysColors`). `heldCombatFog`, which keeps a
chump home under a held Fog (`BlockHeldFog`), counts the Fog only when the
bot's open mana pays its cost colour by colour (`payMana` over
`manaAvailable`). Before, it compared the Fog's mana value with the number
of open mana sources.

Found by data66 (#3615 round 11): 36 all-heuristic four-seat games on
develop `8e287ec66` (roll-up 63), cube and precon decks mixed, lockstep,
rotation, `--block-grace 0`, `GOMAXPROCS=1`. In seed 7970402, turn 8,
group-hug was on 6 life with Fog ({G}) in hand and one untapped Clifftop
Retreat (R or W). Aetherborn Marauder (5/4) and Olivia, Opulent Outlaw
(3/3), both flying with lifelink, came at it. It declared no block and
died. Faerie Mastermind's chump on the Marauder would have left it on 3.

## Replay

| window | develop | branch |
|---|---|---|
| 7970402 turn 8, seat 3's declare blockers | No blocks (`nothing worth doing`) | Block Aetherborn Marauder with Faerie Mastermind (`chump to survive`, +14.40) |

## Head to head

Four-seat Commander at 40 life, two seats with the switch and two without,
rotated, lockstep, `--block-grace 0`, `GOMAXPROCS=1`, turn budget 60. Each
deal was played in both seatings. The tables hold the decks with Fog
effects: group-hug, blc-peace-offering, blc-family-matters, boros-voltron
(seeds 7975000–015), and group-hug, mono-white-weenie, otc-most-wanted,
blc-animated-army (seeds 7975100–115).

| games | decided | on wins | share | 95% CI | Elo | deal pairs on / off / split |
|---:|---:|---:|---:|---|---:|---|
| 64 | 64 | 32 | 50.0% | 38.1–61.9% | 0 | 0 / 0 / 32 |

There were 0 stalls. In every deal the same deck won on the same turn in
both seatings, so the switch changed no game. A Fog held with only the
wrong colours open is rare, so the games can't show a strength change. The
fix removes a clearly wrong decision that lost a game.

## Strength

`boteval strength --seeds 8` (curated) against the pin (`7f9090ce8b6f`),
develop `8e287ec66` and the branch: identical. Both are 32 / 48, 66.7%
(52.5–78.3%), Elo +120, pairs 12 / 4 / 8, and every game has the same
winner on the same turn. The suite is 2362 / 2752 on both.
