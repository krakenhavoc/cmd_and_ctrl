# A gang in the wide swing's defender (#7988)

`Config.WideFindsGangKill` (`attack_wide_gang.go`, one call in
`wideValue`; off = `heuristic-without:WideFindsGangKill`). The wide swing
(`Config.AttackWide`, #6640) models the defender one blocker to one
attacker, so it never saw a gang block that kills an attacker no single
blocker can. Now, after the one-to-one blocks, each attacker left
unblocked is tried from the one worth most down, and `anchoredGang` (the
race's gang: #7545's anchored gang and #7845's first strikers) finds the
cheapest group of the blockers still free that kills it for less than it
is worth. The defender makes that block when it gains by it on the
one-to-one scale: the damage stopped, plus the attacker killed, less the
blockers it loses.

Found by data75 (#3615 round 11): 32 all-heuristic four-seat precon games
on develop `c5efa0d51` (roll-up 71), lockstep, rotation, `--block-grace 0`,
turn budget 40, 40 life, `GOMAXPROCS=1`, decision log `all`,
`work/s82-cards` dump with its 35 `reversible_card` printings flattened.
Tables (seeds 7575000 + 100·t + 0…7):

- T1 `lcc-explorers-of-the-deep, mkc-revenant-recon, m3c-creative-energy, otc-grand-larceny`
- T2 `lcc-explorers-of-the-deep, dsc-death-toll, blc-family-matters, otc-desert-bloom`
- T3 `otc-desert-bloom, m3c-creative-energy, lcc-blood-rites, dsc-death-toll`
- T4 `m3c-graveyard-overdrive, mkc-revenant-recon, blc-squirreled-away, lcc-explorers-of-the-deep`

## Replay

Every declare-attackers window with an attack offered in those 32 games'
logs (2,055 windows), decided with the switch on and off: 4 differ.

| window | off (develop) | on (branch) |
|---|---|---|
| 7575205 round 14, seat 0 (otc-desert-bloom on 15), seq 2548 and 2549 | `a swing of 2 at a seat with fewer blockers, 14 through (+4.20)`: Rumbleweed, then Yuma, Proud Protector (6/6, the commander), at blc-family-matters on 16. In the game, its two Phyrexian Golems (3/3, first strike from Blade Splicer) double-blocked Yuma and killed it in the first-strike step for nothing | pass: no swing |
| 7575101 round 5, seat 3 (Satya, 3/5 menace), seq 813 | `a swing of 2 … 7 through (+2.22)` at heuristic1, whose Topography Tracker (4/4) and Deeproot Elite (3/3) together kill Satya | Satya attacks heuristic0 alone: `undefended (+0.52)` |
| 7575304 round 5, seat 1 (Satya, 2/4 menace), seq 927 | `a swing of 2 … 5 through (+1.84)` at heuristic3, whose Ape (3/3, lives through Satya) and Persistent Constrictor (5/3) together kill it | Satya attacks heuristic2, whose one untapped creature can't block menace alone: `undefended (+0.58)` |

`bad-attack-f8d1e278-2549-s0` (the second Yuma window) joins the strength
suite. `TestAWideSwingSeesTheGolemsGang` checks that today's heuristic
keeps Yuma home there and sends it with the switch off.

## Head to head

Four-seat Commander at 40 life, two seats with the switch and two without
(`heuristic,heuristic-without:WideFindsGangKill,…`), both seatings of
every deal, rotation, lockstep, `--block-grace 0`, `GOMAXPROCS=1`, turn
budget 40, on the four tables above, seeds 7575100–107, 7575200–207,
7575300–307 and 7575400–407.

| games | decided | on wins | share | 95% CI | deal pairs on / off / split |
|---:|---:|---:|---:|---|---|
| 64 | 64 | 32 | 50.0% | 38.1–61.9% | 1 / 1 / 30 |

There were 0 stalls and 0 draws. In 29 of the 32 deals the same deck won on
the same turn in both seatings, so the deck decided almost every deal and
no strength change shows. The switch changes 4 of 2,055 attack windows. It
removes a clearly wrong read: a commander sent into a free gang block that
its own model said nobody would make.

## Strength

`boteval strength --seeds 4` (curated) against the pin (`7f9090ce8b6f`),
`GOMAXPROCS=1 --parallel 1`, develop `4b2953906` (roll-up 72) and the
branch: identical. Both are 16 / 24, 66.7% (46.7–82.0%), Elo +120, pairs
5 / 1 / 6, and all 24 games have the same winner on the same turn. The
suite is 2510 / 2774 on develop and 2511 / 2775 on the branch (the new
combat position, which the pin also passes: 836 → 837), with 0 new misses.
