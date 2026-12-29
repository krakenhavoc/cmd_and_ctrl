# #7943: where the pile-on still comes from, and the attrition plan's chips (pile3)

Round 11, A, lane pile3. Measured on develop `fbb733bd6` (roll-up 144), 2026-12-28 UTC; rebased onto `5e18f9b42` (roll-up 149) and the tests re-run there.

**Short answer.** At focus1's split-B tables (the watched seat is `random`,
the seat with the fewest blockers) the bots already split their attacks
almost evenly in the rounds where no seat falls. Most of the 1.99× is the
measure itself plus kills:

- About half of the excess is what an *even* table reads. Three seats hit a
  watched seat that deals no harm, while two hit each other seat, so even
  targeting shows about 1.5× there.
- About 70% of the rest comes in the rounds where a seat falls. Kills
  are never discounted (owner decision 2026-12-25).
- The rest, +0.38 ± 0.14 life a round in the rounds where no seat falls, is
  mostly the attrition plan. It tries an open seat first and sends a chip
  there (free damage, "0 of mine for 0 of theirs and 10 sure now") without
  reading the threat scale the per-attacker price weighs that damage by.

`Config.SpreadAttritionChips` stops the plan sending such a chip at a seat
far behind the table, and leaves those attackers to the per-attacker price
and its open-seat rules. On 576 games the excess fell from **+2.21 ± 0.19
to +2.05 ± 0.19** life a round (1.99× → 1.90×), paired **−1.19 ± 0.50
life a game**. Targeting in the rounds where no seat falls fell from
+0.38 ± 0.14 to **+0.21 ± 0.14**. The suite is unchanged (0 new misses).

## Setup

This is focus1's `boteval arena --pressure` setup, unchanged except for the
number of games:
- Four seats, lockstep, `--rotate`, `--block-grace 0`, turn budget 40, 40
  life, `GOMAXPROCS=1`, the `work/s82-cards` dump with its 35
  `reversible_card` printings flattened.
- The lineups are #8030's L0–L2, each in four deck shifts, 4 rotated games
  an invocation. The usual 48 games are offset 0, seeds `8030000 +
  100·lineup + 10·shift + game`. pile3 adds offsets 1–11 (`+ 1000·k`), so
  **576 games** a build on the same deals for both builds.
- Split B only: the watched seat (contestant 0) is `random`.

`boteval pressure` now prints the excess itself (`pressure_excess.go`),
using strength24's formula. It counts the rounds that start with all four
alive. A seat's loss is its life at the round's start minus its life at
the next round's start (its final life after the last round), with the
later life clamped at 0 and the loss clamped at 0. The excess is the
watched seat's loss minus the mean of the other three, with a 95% normal
interval. The new columns:

- **harm excess**: the same excess read off the harm records (damage plus
  drains by source and victim), each seat's total capped at its
  round-start life.
- **even**: the excess if every seat had split that round's harm evenly
  across its three opponents.
- **targeting**: harm − even, paired per round. It is the part due to whom
  the seats chose to hit.
- A round **falls** when a seat's harm reaches its round-start life or its
  next life is 0 or less.

## Where the excess comes from (develop, 576 games)

| rounds | count | life lost watched / other | excess | harm excess | even | targeting |
|---|---|---|---|---|---|---|
| every four-alive round | 4404 | 4.44 / 2.23 (1.99×) | +2.21 ± 0.19 | +2.24 | +1.14 | +1.10 ± 0.17 |
| no seat falls | 3828 | 3.02 / 1.81 (1.67×) | +1.21 ± 0.15 | +1.25 | +0.87 | +0.38 ± 0.14 |
| a seat falls | 576 | 13.83 / 4.98 (2.78×) | +8.85 ± 0.86 | +8.81 | +2.96 | +5.85 ± 0.78 |

`random` deals about 0.02 life a round to each opponent, so a heuristic
seat is hit by two seats and the watched seat by three. On the first 48
games alone, targeting in the no-fall rounds read −0.05 ± 0.45. The 576
games show it is real but small.

**By reason.** To find the no-fall part, 96 games (offsets 1–2) were
replayed with `--decision-log --decision-log-mode all`. 95 of the 96
replays matched the unlogged games exactly (winner, final life totals and
turn count). Each heuristic attacker was scored +1 when it
went at the watched seat and −½ when it went at one of that bot's other two
opponents, per 100 four-alive rounds:

| reason (head) | no seat falls (630 rounds) | a seat falls (96 rounds) |
|---|---:|---:|
| attrition | **+15.0** | +1.6 |
| two-turn race | **+10.5** | +92.2 |
| all-in for the kill | −0.6 | +118.2 |
| blockers can't profit | −2.9 | −14.6 |
| undefended (the per-attacker price) | −7.9 | −11.5 |

Of the attrition attacks at the watched seat, 106 of 106 (offset 2) were
chips: "0 of mine for 0 of theirs and N sure now". `openSeatsFirst` sends
the plan to an open seat first, and the plan takes the first seat with a
line. So the watched seat, usually the only open one, drew every chip at
full price. The per-attacker `undefended` price weighs the same damage
there at the seat's threat scale (×0.25–0.5 for a seat far behind) and
sent fewer attackers there than an even split.

## The change: `Config.SpreadAttritionChips`

- In `planAttritionWith` (`attrition.go`), a line that trades nothing (no
  creature dies on either side) and starts no line already under way is a
  chip (`spreadsChips`).
- If the first line the plan finds is a chip at a seat far behind the
  table, the plan sends nothing (`chipLeftToPrice`). Far behind means a
  point of damage there is worth `chipFarBehind` 0.5 or less at the threat
  scale times this round's spread scale (`chipScale`). Each attacker then
  goes where the per-attacker price sends it, with #6609's open-seat rules
  included, or it stays home.
- A chip keeps its seat when an attacker in its swing has a hit trigger of
  its own (`swingHitTrigger`, as `hitTriggerValue` reads one, Ninjas
  included).
- A line that trades, or one already under way, is taken as before. Kills,
  races, lethal pushes and the open-seat rules are untouched.
- Off in `BaselineConfig` and in the arena's
  `heuristic-without:SpreadAttritionChips`. It adds no seam. It reads
  `threatDamageScale` and `spreadScale` and edits no pricing file.

### Four versions, measured

All on 576 games, the same deals, develop `fbb733bd6`. The paired column
is the excess summed per game, branch minus develop.

| version | rule | excess | paired, life a game | no-fall targeting | suite new misses |
|---|---|---|---|---|---:|
| develop | — | +2.21 ± 0.19 (1.99×) | — | +0.38 ± 0.14 | — |
| v1 | weigh chips across seats by threat × spread, take the best | ≈ develop on 248 games (attrition at watched 321 → 312) | — | +0.61 → +0.53 | not run |
| v2 | v1, and drop a chip at any seat with scale below 1, going on to the next seat | +1.66 ± 0.19 (1.70×) | −3.97 ± 1.03 | −0.19 ± 0.14 | 3 |
| v3 | drop a chip only at a seat ≤ 0.5 and without a hit trigger, going on to the next seat | +2.00 ± 0.19 (1.88×) | −1.53 ± 0.61 | +0.16 ± 0.14 | 0, but fails `TestAttritionGoesAtAnOpenSeat` |
| **v4 (kept)** | v3's test, but the plan then sends nothing and the prices decide | **+2.05 ± 0.19 (1.90×)** | **−1.19 ± 0.50** | **+0.21 ± 0.14** | **0** |

- **v1** did almost nothing, because the watched seat was usually the only
  seat with a chip.
- **v2 and v3** went on to the next seat's line. That seat sits behind the
  open one in `openSeatsFirst`'s order because it can block, so the chip
  went past blockers that could only chump. That is the "press past chump
  blockers" rule the owner closed on #7943 (2026-12-27). It is also what
  #6609's open-seat rule prevents and `TestAttritionGoesAtAnOpenSeat`
  pins: Goreclaw into Adeline. v2 missed three judged positions, all free
  damage at an open seat the judge wanted taken:
  - `judged-02a5dffd-1664-s1`: Yuriko's reveal at a seat at ×0.43.
  - `judged-322a3ea8-997-s3`: Rendmaw at the tapped-out seat at ×0.79.
  - `judged-7e6d0215-503-s2`: Goreclaw at the open seat for Old Gnawbone's
    Treasures at ×0.66.
- **v4** keeps the open-seat rule. The per-attacker price weighs each
  attacker at the seat's threat scale and keeps one home when it is
  needed there, so fewer go at the far-behind seat. It is most of v3's
  gain without v3's wrong attacks.

### v4 against develop, 576 games, the same deals

| | develop | v4 |
|---|---|---|
| four-alive rounds | 4404 | 4419 |
| life lost watched / other | 4.44 / 2.23 (1.99×) | 4.32 / 2.28 (1.90×) |
| excess | +2.21 ± 0.19 | +2.05 ± 0.19 |
| no seat falls: excess / even / targeting | +1.21 / +0.87 / +0.38 ± 0.14 | +1.05 / +0.88 / +0.21 ± 0.14 |
| a seat falls (576 rounds each): excess / targeting | +8.85 / +5.85 ± 0.78 | +8.69 / +5.60 ± 0.78 |
| attrition attackers at watched / at each other seat | 1403 / 677–701 | 981 / 689–722 |
| undefended attackers at watched / at each other seat | 1291 / 1259–1281 | 1512 / 1290–1326 |
| dogpiles | 28 / 1287 rounds | 28 / 1288 rounds |
| stalls | 0 | 0 |

Paired by game: −1.19 ± 0.50 life of excess a game. 451 of 576 games ended
identically (winner and final life totals), and 537 had the same winner.
v4 was built for this run on `fbb733bd6` with the branch's
`attack_spread.go` and `attrition.go` change, so it compares with the
develop games. The branch itself is rebased onto `5e18f9b42`.

## Strength

**Head to head** (v4, the branch rebased onto `5e18f9b42`): two seats with
the switch against two without (`--baseline
heuristic-without:SpreadAttritionChips`, so the other side plays
develop's attrition), on the six precon tables. Each deal is played in both
seatings. Eight processes of `boteval strength --tables precon --no-suite
--parallel 1 --seeds 4` ran at `--seed` 790800, 790804, …, 790828, with
`GOMAXPROCS=1` and `GOMEMLIMIT=3000MiB`: fresh deals 790800–790831,
**384 games**.

| deals | v4 / off | share (Wilson 95%) | Elo | pairs (v4 both / off both / split) |
|---|---|---|---|---|
| 790800–815 | 95 / 97 | 49.5% (42.5–56.5) | −4 | 0 / 1 / 95 |
| 790816–831 | 96 / 96 | 50.0% (43.0–57.0) | 0 | 0 / 0 / 96 |
| **all** | **191 / 193** | **49.7% (44.8–54.7)** | **−2 (−37 to +33)** | 0 / 1 / 191 |

By table it was 32 / 32 at five tables and 31 / 33 at DSC. There were 0
stalls, and the mean winning turn per process was 11.8–13.2 for both
sides. Seat order decided 191 of the 192 deals. The one deal the
switch-off side won in both seatings is 790814 (DSC), which v3 also lost
both ways.

v3 measured the same way came out at 189 / 195 (49.2%, 44.3–54.2), pairs
0 / 3 / 189. A first attempt at 576 games was stopped at table 0 when it
ran at about 1.9 minutes a game.

**Suite** (`boteval strength --no-games`):
- On `5e18f9b42`: v4 2809 / 2999 against 2809 / 2999 with the switch off
  (`--current heuristic-without:SpreadAttritionChips`), with 0 new misses
  and 0 fixed.
- On `fbb733bd6`: v3 2804 / 2993 against develop's 2804. v2 was 2801, with
  the three misses above.

## Left open

- **The two-turn race** (+10.5 attackers past even at the watched seat per
  100 no-fall rounds) is a kill next turn. Spread2's `spreadRaceKey`
  already weighs a race at a seat hit hard this round a turn slower. A
  further discount would pass up kills, which the owner's rule keeps.
- **The rounds where a seat falls** (+5.85 targeting) are kills and the
  presses that set them up. pile2 measured that discounting them misses
  judged positions (#7943, 2026-12-26).
- **v2's remaining effect** comes from chips sent past blockers that can
  only chump. That is the rule the owner closed on #7943 on 2026-12-27, so
  it is not pursued.
- **The measure.** A watched seat that deals no harm reads about 1.5× at an
  even table. A spread change should be compared on `targeting` in the
  no-fall rounds, which reads 0 at an even table, not on the 1.99×.

## Games tally

The 384 head-to-head games are logged under [`games-tally/`](games-tally/)
(`20261229T020527Z` to `20261229T023917Z`). Their rev reads
`fc02f5b3207f`: that is the commit under the then-uncommitted v4 change
they ran. The 576-game pressure runs are not tallied: `boteval arena`
without `--out` under `docs/` writes none.
