# #7943: the pile-on measured by attacks chosen against attacks available (pile4)

Round 11, A, lane pile4. Branch `feat/bot-r11-pile4-1`, on develop
`38a9116db` (roll-up 154) with `feat/bot-r11-pile3-1`'s three commits
under it. Measured 2026-12-29 UTC.

**Short answer.** Measured by attacks chosen against attacks available,
develop's bots don't single out the fewest-blocker seat: over 370 split-B
games its share of the attackers that could reach it is **+7.0 ± 2.0**
per 100 over an even split, and **−1.6 ± 1.6** per 100 over what any
other seat showing the same board drew. The whole of the old 1.94× is the
measure and the board: that seat is open in 92% of the attackers' options
against 23% for the others, and the bots send attackers at an open seat
wherever it sits. By reason, two plans still put more there than its board
draws: the two-turn race (+333 attackers over 9,350) and the all-in kill
(+230), then the attrition chips pile3 handled (+171). The per-attacker
price already sends fewer (−409). The one more step here,
`Config.SpreadFarBehindRaces`, sends an as-fast, as-sturdy race at a seat
nearer the lead before one at a seat far behind, at four-seat tables. It
changed 2 of 69 paired games and moved nothing beyond noise; the strength
run and the suite are unchanged.

## Why the life-lost excess misleads

The number every strength run has quoted since strength24 is the watched
seat's life lost a round minus an average other seat's. At focus1's split B
(the watched seat is `random`, the fewest-blocker seat) it reads about 2×.
pile3 showed about half of that is the measure: `random` deals no harm, so
three seats hit it while two hit each other seat, and an even table reads
about 1.5× there. The rest mixes targeting with the board: the seat with
no blockers is open to every attacker, and it is often the one already
losing, so kills land there.

## The new measure (`botarena/pressure_choice.go`)

`--pressure` now records every declared attacker as a choice: the seat it
went at, the seats its legal attack moves offered, and each seat's
untapped creatures and life at that moment. `boteval pressure` takes the
attackers sent by the other seats that could have gone at the watched seat
and sets their picks there beside two baselines:

- **even**: each attacker split evenly over its options (1/k each);
- **matched**: each option weighted by how often the other seats'
  attackers chose a seat *other than the watched one* showing the same
  board: untapped creatures 0, 1, 2 or 3+, and life 1–15, 16–30 or 31+.

The excess is picks minus the baseline per 100 such attackers, with a 95%
interval over games (each game a cluster). Over the matched baseline it
reads about 0 when the watched seat draws what any seat on its board
draws, whatever that board is. The same table split by the reason that
sent each attacker shows which plan puts attackers there past matched.
The life-lost excess and pile3's even-table `targeting` column are still
printed beside it.

Unit tests: `pressure_choice_test.go` (a watched seat that is the only
open seat reads +66.7 over even and 0 over matched when open seats
elsewhere draw every attacker too; a same-board pile-on reads +66.7 over
matched; the watched seat's own attackers are not counted).

## Setup

focus1's `boteval arena --pressure` setup (#8030), split B only: four
seats (`random` as contestant 0, three heuristic seats), lockstep,
`--rotate`, `--block-grace 0`, turn budget 40, 40 life, `GOMAXPROCS=1`,
the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened. Lineups L0–L2, four deck shifts each, 4 rotated games an
invocation, at seeds `8030000 + 1000·k + 100·lineup + 10·shift + game`,
pile3's offsets k = 0–11. "develop" is a binary with the measurement and
pile3's commits but not pile4's switch, seating
`heuristic-without:SpreadAttritionChips`, so it plays develop's decisions.

**develop** ran offsets k = 0–7: 95 of the 96 invocations finished (one,
seed 8035120, ran a single game for over 30 minutes and was stopped), and
`boteval pressure` read 370 games. The 576 the lane asked for didn't fit
the time box: the box has 4 cores and 15 GB, and five arena runs were
killed for memory alongside `go test` and the strength runs; their
invocations were re-run. **pile3** (`heuristic-without:SpreadFarBehindRaces`)
and **pile4** (`heuristic`) ran on the branch binary at offsets 0–2,
paired on the same deals: 69 and 70 games, 69 paired.

## The corrected baseline on develop (370 split-B games)

The old measure, for comparison (pile3's `pressure_excess.go`):

| rounds | count | life lost watched / other | excess | harm excess | even | targeting |
|---|---|---|---|---|---|---|
| every four-alive round | 2841 | 4.39 / 2.26 (1.94×) | +2.13 ± 0.22 | +2.20 | +1.15 | +1.05 ± 0.20 |
| no seat falls | 2470 | 3.01 / 1.86 (1.62×) | +1.15 ± 0.18 | +1.24 | +0.87 | +0.37 ± 0.17 |
| a seat falls | 371 | 13.57 / 4.96 (2.74×) | +8.61 ± 1.03 | +8.61 | +3.04 | +5.56 ± 0.97 |

That agrees within noise with pile3's develop row (+2.21 ± 0.19, 1.99×,
no-kill targeting +0.38 ± 0.14, over 576 games at `fbb733bd6`).

The new measure:

| attackers that could reach the watched seat | at it | even | matched | excess over even | **excess over matched** | power at it / matched | power excess over matched | options open (watched / other) |
|---|---|---|---|---|---|---|---|---|
| 9350 | 4199 (44.9%) | 3545.5 (37.9%) | 4348.7 (46.5%) | +7.0 ± 2.0 | **−1.6 ± 1.6** | 13461 / 13796 | −1.2 ± 1.6 | 92% / 23% |

- **Over an even split** the watched seat draws 7 more attackers per 100.
  That is the same pull the life-lost excess shows, without the seat's own
  missing harm in it.
- **Over its board** it draws 1.6 fewer per 100 (interval −3.2 to 0.0).
  Any seat that shows no untapped creatures and the same life band draws
  the same share. The board-matched baseline counts planeswalker attacks
  as choices too (206 attackers, none at `random`, which has none); left
  out, the excess is about −0.7 per 100.
- Dogpiles: 13 of 822 three-attacker rounds (2%).

By the reason that sent the attacker (picks at the watched seat minus the
matched expectation):

| reason | attackers | at watched | matched | past matched |
|---|---|---|---|---|
| undefended | 2739 | 796 | 1204.7 | −408.7 |
| attrition | 1655 | 907 | 736.5 | +170.5 |
| all-in for the kill | 1326 | 908 | 677.6 | +230.4 |
| two-turn race | 1316 | 948 | 614.8 | +333.2 |
| a swing of | 1280 | 373 | 569.6 | −196.6 |
| blockers can't profit | 376 | 27 | 183.6 | −156.6 |
| attack planeswalker | 206 | 0 | 90.2 | −90.2 |
| the swing wins the game | 113 | 106 | 104.6 | +1.4 |
| one of | 76 | 41 | 35.3 | +5.7 |
| my own sweep removes it after combat | 62 | 39 | 27.8 | +11.2 |
| other (8 reasons) | 201 | 54 | 104.1 | −50.1 |

The plans that end a game (the all-in kill, the race) and pile3's
attrition chips send more at the seat far behind than its board draws; the
per-attacker prices send less, and they cancel. The kills are kept by the
owner's rule. The race is a kill next turn, so it is left in place too;
only its choice between two seats is touched below.

**Suggestion for whoever measures the pile-on next:** quote the
`excess over matched` column. It reads 0 at a table that treats the
watched seat as any seat on its board, it doesn't depend on whether the
watched seat deals harm, and the by-reason table names the plan behind
any excess.

## The step: `Config.SpreadFarBehindRaces` (`attack_spread.go`, `race.go`)

`planRace` weighs the races across seats by `swingKey`: turns, then
fragility, then free kills, then sure damage. The open seat far behind
wins the last of those, as every attacker connects there. The switch adds
`swingKey.behind`, ranked after the free kills and before the sure
damage: at a table with three or more live opponents, of two races that
end as soon, as sturdily and as cheaply, the one at a seat nearer the
lead goes first. "Far behind" is pile3's chip test (`chipScale` ≤ 0.5). A
faster or sturdier race at that seat, and the only race, are sent as
before, so no kill next turn is passed up.

The first version ranked such a race a whole turn slower, as
`spreadRaceKey` does for a seat hit hard this round. It failed three race
tests: `TestRaceGoesAtTheSeatItConnectsWith` (#6609),
`TestNoNewRaceAtASeatAnotherFinishesFirst` and
`TestRacePrefersTheSeatWithDamageToSpare`. Ranking it after the free kills
fixed the first two. The third is race_sturdy_test.go's
`judged-6574b032-1382-s1` at a three-seat table (both races sturdy, the
open seat takes the damage for certain), so the switch applies only with
three or more live opponents, and with two the sure damage decides as
before.

Tests: `race_far_behind_test.go` (two as-fast races at a four-seat table
go at the seat nearer the lead, and at the seat far behind with the
switch off; the only race still goes at the seat far behind).

### Before and after (pile3 → pile4, 69 paired split-B games, offsets 0–2)

| | pile3 | pile4 |
|---|---|---|
| games identical (same life and decisions per seat) | — | 67 of 69 |
| two-turn race attackers at the watched seat | 144 of 208 | 137 of 207 |
| excess over matched, per 100 | −4.4 ± 4.1 | −4.3 ± 4.1 |
| life-lost excess (1.96× → 1.92×) | +2.12 ± 0.52 | +2.05 ± 0.51 |
| no-kill targeting | +0.29 ± 0.40 | +0.24 ± 0.39 |
| dogpiles | 2 / 164 | 2 / 165 |

The two games that changed are 8030202 and 8031100. Nothing moved beyond
noise: the switch changed the play in 2 games of 69.

### Strength against the pin

`boteval strength --tables curated --seeds 4` (pin `7f9090ce8b6f`), with
`--current heuristic-without:SpreadFarBehindRaces` and with
`--current heuristic`: **the same 24 games, with the same winner on the
same turn**. Both 17 / 24, 70.8% (Wilson 50.8–85.1%), Elo +154 (+6 to
+302), pairs 5 / 0 / 7. Suite: 2816 / 3004 both ways (judged 2392 /
2580), 0 new misses.

## Also on this branch

`TestUltimatePremiumNeedsTheDamageToLand` (roll-up 154, bot286) fails
with pile3's `SpreadAttritionChips` on: its fixture's open seats are far
behind, so the attrition chip is left to the per-attacker price, which
attacks Elspeth, and the fixture's own comment says the plan should go at
an open seat. The test now turns the chips off on both sides, as what it
pins is the premium. `feat/bot-r11-pile3-1` alone fails it on develop
`38a9116db`.

The games are not tallied: `boteval arena` writes no tally, and the
strength runs used `--no-tally`.

