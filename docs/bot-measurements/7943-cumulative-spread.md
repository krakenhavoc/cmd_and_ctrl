# #7943: spreading attacks by cumulative harm (pile2, not kept)

**What was tried.** `Config.SpreadCumulative` (`attack_spread.go`) extends
spread2's `SpreadAttacks` from this round to the whole game. A seat whose life is
below the bot's other opponents' average has taken the table's harm over the
game. Each point it is behind takes `SpreadCumWeight` off a point of ordinary
damage there (stacking with this round's excess, down to the same `SpreadFloor`
0.25). With `SpreadCumHardHit` or more behind, the seat reads as hit hard: no open
door, attrition tries it last, a race there is weighed a turn slower, and no new
race or attrition line starts there. Kills this turn are untouched. The reason tag
is `(worn down ×…)`, and `boteval pressure` counts it as `worn`. No new seam: it
reads `PlayerView.Life`. Develop is `289faa702` (roll-up 112).

**Result: not kept.** No variant cut the weak seat's excess past noise without
regressing the judged suite. The reference branch `feat/bot-r11-pile2-1` holds v4.

## Pressure (`boteval arena --pressure`, split B)

focus1's setup unchanged: `--seats random,heuristic,heuristic,heuristic`, three
lineups × four deck shifts × four rotated games = 48 games on seeds `8030000 +
100·lineup + 10·shift + game`, `--lockstep --rotate --block-grace 0 --turn-budget
40 --starting-life 40 --pressure`, `GOMAXPROCS=1`, the flattened `work/s82-cards`
dump. strength23/24's formula. The develop row reproduces strength24's RU110 row
within noise (373 rounds, +1.91 ± 0.60, 3 dogpiles).

| variant | weight | hard hit (behind) | rounds | life lost watched / other | excess (life/round) | no-kill rounds' excess | per-game excess vs develop (paired) | dogpiles (on watched) | suite new misses |
|---|---:|---:|---:|---|---|---|---|---|---:|
| develop | — | — | 368 | 3.95 / 2.16 (1.83×) | +1.79 ± 0.62 | +0.85 ± 0.47 | — | 3/97 (3) | — |
| v1 | 0.03 | off | 363 | 4.23 / 2.09 (2.02×) | +2.14 ± 0.64 | +1.07 ± 0.51 | +2.5 ± 3.2 | 2/93 (2) | 0 |
| v2 | 0.03 | 10 | 374 | 4.06 / 2.26 (1.80×) | +1.84 ± 0.63 | +0.89 ± 0.53 | +0.6 ± 3.0 | 3/97 (3) | 9 |
| v3 | 0.05 | 6 | 388 | 4.16 / 2.43 (1.71×) | +1.73 ± 0.62 | +0.70 ± 0.50 | +0.2 ± 3.8 | 2/98 (2) | 13 |
| **v4** | 0.08 | 3 | 400 | 3.94 / 2.49 (1.58×) | **+1.46 ± 0.58** | +0.49 ± 0.47 | −1.6 ± 3.7 | **0/101** | **24** |
| v5 | 0.03 | 3, plans only | 381 | 4.27 / 2.31 (1.85×) | +1.96 ± 0.62 | +1.05 ± 0.52 | +1.8 ± 4.0 | 1/101 (1) | 5 |

v5 is v4's hard hit on the race and attrition plans only (the open-seat rule
reads this round alone), with v1's weight.

**Reading.**

- **Most of the excess is kills.** On develop, 386 of the 659 life of excess comes
  in the 48 four-alive rounds in which a seat dies, mostly the random seat. The
  rule keeps kills, so no pricing term reaches that part.
- **The rest moves between reasons, not away from the weak seat.** v5 cut two-turn
  races at the watched seat from 126 to 76 attackers. All-in kills there rose
  from 96 to 127, and its life lost a round went up, not down. Of v1's 70 `worn`
  attackers, only 18 were at the watched seat: the threat scale already prices
  damage there low.
- **v4's per-round drop is dilution.** The watched seat's own loss a round is
  unchanged (3.95 → 3.94). The ratio falls because the other seats lose more
  (2.16 → 2.49) and games run longer (368 → 400 four-alive rounds). Per game,
  paired on the same seeds, its excess moved −1.6 ± 3.7 life: noise.
- **The suite pushes back.** v4's 24 new misses are judged attack positions:
  free damage at the seat with no blockers, and pressing a low seat toward a kill
  (Edgar at a seat on 11, Adeline at 13 with 17 commander damage). v5 still misses
  5 of the second kind.

## Strength (v4)

`boteval strength --tables precon --seeds 48 --seed 785600`, six precon tables,
fresh deals 785600–785647 in both seatings, **576 games**, against develop
`289faa702` pinned with `scripts/pin-heuristic.sh`. v4 won **282 of 576: 49.0%
(Wilson 95% 44.9–53.0), Elo −7 (−36 to +21)**. Deal pairs: v4 won both 40, develop
won both 46, split 202. 0 stalls, 0 draws. By table: BLC 47/49, LCC 53/43, MKC
50/46, OTC 42/54 (43.8%, 34.3–53.7), DSC 47/49, M3C 43/53.

**Suite** (same pin): 2690 / 2912 against the pin's 2712, **24 new misses**, all
judged.

So v4 is not weaker in games, within noise, but it doesn't beat noise on pressure
either, and it drops 24 decisions the judged suite calls right. Under the round's
rule it is not kept.
