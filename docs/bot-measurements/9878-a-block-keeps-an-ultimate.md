# A block keeps a planeswalker's ultimate where it is (#9878, S75)

2026-12-28 UTC, bot286 (round 11, A). The audit and the head-to-head games ran on
develop `86e0720c4` plus the branch, and the branch was then rebased onto
`aadbc2f2c` (roll-up 142). Switch: `Config.UltimateDelayNeedsDamage`
(`heuristic/attack_ultimate_block.go`, in `config_attack.go`; off =
`heuristic-without:UltimateDelayNeedsDamage`). It's on in `DefaultConfig` and off
in `BaselineConfig`. What it does:
[bot/9878](../bot/9878-a-block-keeps-an-ultimate-where-it-is.md).

## The audit

The audit was 24 four-seat games with every decision logged: rotated, lockstep,
`--block-grace 0`, `--oracle-text`, on the `work/s82-cards` dump with its
`reversible_card` printings flattened.

- Commander: `atraxa-superfriends, esper-control, jund-landfall,
  mono-white-weenie`, seeds 28600000–011.
- Oathbreaker (`--starting-life 20`): `elspeth-swords, chandra-bolt,
  garruk-overrun, liliana-grasp`, seeds 28600100–111.

| what | count |
|---|---|
| attackers declared at an opposing planeswalker | 242 of 1,205 |
| attacks carrying #6897's ultimate premium (`urgentWalkerAttack` or `redirectToUltimate`) | 97 |
| of those, blocked | 28 |
| of the 25 priced "blocked at a loss" or redirected, blocked | 19 |

Seed 28600103, rounds 11–14: a Beast (5/5, then 4/4) went at Elspeth,
Knight-Errant on 6, 7, 8 and 9 loyalty, at +6.61, +6.93, +7.25 and +7.57. Each
time the Soldier her +1 had made chumped it.

## Games

All runs are two seats with the switch against two without, rotated, lockstep,
turn budget 40, `--block-grace 0`, `--oracle-text`, with the same deals in both
seatings (`on,on,off,off` and `off,off,on,on`). A pair is one deal in its two
seatings.

| table | games | switch on won | Wilson 95% | pairs on both / off both / split |
|---|---:|---:|---|---|
| Oathbreaker `elspeth-swords, chandra-bolt, garruk-overrun, liliana-grasp`, seeds 28610000–023 | 48 | 28 | 58.3% (44.3–71.2%) | 4 / 0 / 20 |
| Oathbreaker `elspeth-swords, tezzeret-counterspell, kenrith-partners, garruk-overrun`, seeds 28610100–123 | 48 | 22 | 45.8% (32.6–59.7%) | 1 / 3 / 20 |
| **Oathbreaker, both tables** | **96** | **50** | **52.1% (42.2–61.8%)** | **5 / 3 / 40** |
| Commander `atraxa-superfriends, esper-control, jund-landfall, mono-white-weenie`, seeds 28620000–015 | 32 | 16 | 50.0% (33.6–66.4%) | 1 / 1 / 14 |
| **all three tables** | **128** | **66** | **51.6% (43.0–60.0%)** | **6 / 4 / 54** |

There were 0 stalls. The switch is inside the noise in games, which is expected
for a rule that changes only some attacks near an ultimate. It's kept because it
removes a wrong price: an ultimate "put back" by damage a block takes.

## What was tried first

- **Withholding the premium whenever any free blocker could block.** On the
  replayed deals it also stopped an Ape at Tezzeret the Seeker on 5, where every
  block lost the defender more than the loyalty it kept ("blockers can't profit"),
  so no block would come (seed 28610113, round 7). Now the block has to gain the
  defender something, as `walkerAttackValue` reads blocks.
- **Withholding `redirectToUltimate` too.** That added the suite miss
  `judged-b21546e3-2424-s2` (#6897's Evolution Sage at Lord Windgrace on 9). A
  redirect moves an attack a race or attrition plan has already sent at the
  walker's controller, so the same creatures can block it either way. It's left
  as it was.

## Suite and strength

`boteval strength --tables curated --seeds 4` against the pin (`7f9090ce8b6f`),
on develop `aadbc2f2c` and on the branch rebased onto it:

| build | games | share (Wilson 95%) | Elo | pairs current both / pinned both / split | suite |
|---|---|---|---|---|---|
| develop `aadbc2f2c` | 15 / 24 | 62.5% (42.7–78.8%) | +89 | 3 / 0 / 9 | 2802 / 2991, 0 new misses |
| branch | 15 / 24 | 62.5% (42.7–78.8%) | +89 | 3 / 0 / 9 | 2802 / 2991, 0 new misses |

Both builds play the same 24 games and miss the same positions.

The guard tests are in `attack_ultimate_block_test.go` (a chump keeps the loyalty;
nothing can block; a block that doesn't pay; a trampler's excess) and
`attack_ultimate_block_internal_test.go` (#9180's Hydra window with Elspeth on 6).

What the games can't show: whether the walker's controller ever reaches its
ultimate in these decks. Elspeth's −8 and most other ultimates aren't fired by the
heuristic (#7912), so an ultimate "put back" is mostly a price on paper.
