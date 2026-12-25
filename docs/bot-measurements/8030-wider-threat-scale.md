# #8030: a wider clamp on the threat-weighted damage scale

**What changed.** `threatDamageScale` (`table_threat.go`,
`Config.ThreatWeightedAttacks`) prices a point of ordinary attack damage at a
defender by the opponents' count times its share of their threat `Score`. The
clamp on that multiple went from [0.5, 1.5] to [0.25, 2.0]. This is the owner's
option 3 from focus1's measurement on #8030. The open-seat rules,
`leaderBoost` and the life-lost premium in `Weights.Threat` are unchanged. There
is no switch: the knob is `ThreatWeightedAttacks`, and
`heuristic-nothreatdamage` still turns it off.

## Pressure (`boteval arena --pressure`)

Four seats, lockstep, `--rotate`, `--block-grace 0`, turn budget 40, 40 life,
`GOMAXPROCS=1`, the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened. focus1's three lineups and seeds, `8030000 + 100·lineup + 10·shift +
game`, with 3 lineups × 4 deck shifts × 4 rotated games = 48 games a split. The
watched seat is contestant 0: the heuristic in A and `random` in B. Develop is
`99ec60b66` (roll-up 80). All 192 games ended normally, with no stalls and none at
the turn budget.

Per round with all four alive. Excess is the watched seat's life lost a round
minus an average other seat's, with a 95% interval.

| split | build | rounds | attackers at watched / other | life lost watched / other | excess (life/round) | dogpile rounds | watched out first |
|---|---|---:|---|---|---|---|---:|
| A heuristic | develop | 379 | 0.78 / 0.84 | 2.78 / 2.80 (0.99×) | −0.01 ± 0.53 | 8/143 (6%) | 10/48 |
| A heuristic | branch | 379 | 0.78 / 0.84 | 2.80 / 2.80 (1.00×) | +0.00 ± 0.53 | 8/143 (6%) | 10/48 |
| B random | develop | 356 | 1.22 / 0.56 | 4.39 / 2.04 (2.15×) | +2.35 ± 0.91 | 21/99 (21%), 20 on watched | 30/48 |
| B random | branch | 358 | 1.16 / 0.56 | 4.26 / 2.00 (2.13×) | +2.26 ± 0.88 | 18/95 (19%), 17 on watched | 29/48 |

47 of the 48 A games and 40 of the 48 B games are identical move for move. The
clamp rarely binds. Measured from the recorded table scores over (active seat,
opponent) pairs, the multiple fell below 0.5 in 2.3% of pairs in A and 7.4% in B,
and above 1.5 in 3.6% and 7.3%. It fell below 0.5 in 27% of pairs where the
random seat was the defender. Most damage at a seat far behind comes from
plans the scale doesn't touch: the open-seat skip, races, attrition and all-in
kills.

At a runaway leader (leader over second at 2.0 or more), the leader's harm share
went from 34% to 33% and its life-loss share from 20% to 18% in B. In A both
stayed at 35% and 25%. Neither moved beyond noise.

## Strength

`boteval strength --tables precon --seeds 4` (six precon tables, 48 games, seeds
1000–1003), develop and the branch, each against the pin. Both scored 36 of
48 (75.0%, 61.2%–85.1%), Elo +191, with 0 stalls. All 48 games had the same
winner on the same turn.

The suite went from 2593 to 2592 of 2810. The one new miss is
`judged-53b1b4e2-576-s1` (#6795's Danitha window). Danitha's 2 free damage at a
seat with no creatures was worth +0.02 at the old 0.5 floor. At the new floor
it prices under holding Wild Slash, so the bot passes. That is the change doing
what it is for, by two hundredths of a point. It is now a known miss, and
`TestFreeDamageAtAnOpenSeatIsSent` pins the pass. The crack-back growth tests'
board gave seat 1 nothing at all, so the Bear's attack there fell to the floor
too. Seat 1 now has six lands so that those tests still weigh the attack.

## What the games can't show

A casual human sits between A and B: they block and develop, which random-legal
doesn't. Two hundred games at this size can't separate a change of 0.1 life a
round. The measured effect is small, as focus1 predicted for this option. It
lowers the dogpile count a little and doesn't make the bot weaker.
