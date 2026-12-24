# Threat and politics in four-player games (#3615, S75)

A baseline-and-diagnose pass on the curated decks, aimed at
four-player politics: who leads the table, where the damage goes, and
the archenemy. The dump and the three tables are the second pass's. All
runs: four seats, `--rotate --lockstep`, turn budget 60, 2026-12-13 and
-14 UTC. Baseline is develop `7f9090ce8`; the threat model (#6565) and
#6564's speed-up change no decision, so they share it. The branch was
measured on `af74bc0e7` and rebased onto the spell-and-target pass
(#6576) and the choices pass (#6577) afterwards without a second run. No game drew or
hit the turn budget. One head-to-head game stalled on its wall clock
while the machine was out of memory; its rotation block was replayed.

Baseline and the branch, all four seats `heuristic`, seeds 1000–1047 on
each table (144 games, 48 seat-games per deck):

| Deck | Wins before | Wins after |
|---|---|---|
| mono-red-aggro | 19, 39.6% (27.0–53.7) | 19, 39.6% (27.0–53.7) |
| simic-ramp | 8, 16.7% (8.7–29.6) | 10, 20.8% (11.7–34.3) |
| esper-control | 11, 22.9% (13.3–36.5) | 9, 18.8% (10.2–31.9) |
| mono-black-aristocrats | 10, 20.8% (11.7–34.3) | 10, 20.8% (11.7–34.3) |
| mono-green-stompy | 6, 12.5% (5.9–24.7) | 3, 6.2% (2.1–16.8) |
| mono-white-weenie | 17, 35.4% (23.4–49.6) | 21, 43.8% (30.7–57.7) |
| boros-voltron | 18, 37.5% (25.2–51.6) | 16, 33.3% (21.7–47.5) |
| wubrg-dragons | 7, 14.6% (7.2–27.2) | 8, 16.7% (8.7–29.6) |
| mono-blue-artifacts | 3, 6.2% (2.1–16.8) | 9, 18.8% (10.2–31.9) |
| izzet-spellslinger | 15, 31.2% (19.9–45.3) | 14, 29.2% (18.2–43.2) |
| orzhov-aristocrats | 25, 52.1% (38.3–65.5) | 20, 41.7% (28.8–55.7) |
| gruul-counters | 5, 10.4% (4.5–22.2) | 5, 10.4% (4.5–22.2) |
| all | 144 of 576 | 144 of 576 |

The baseline is the fourth pass's final run game for game. With every seat on one policy the deck win rates move only against each
other, so the table measures the decks, not the policy. The other
numbers: mean turns 11.17 and 11.22, stranded own turns 112 of 5391
(2.1%) and 117 of 5414 (2.2%), idle own turns 17.2% and 17.7%, missed
land drops on turns 2–4 189 of 1728 both times, 0.28 mulligans per keep,
plan misses 91 of 1542 and 89 of 1511.

The baseline's decision logs (12 games, seeds 1000–1003 on each table)
and 72 more with the logs in `escalated` mode (seeds 1000–1023) were
read for where the attacks went. Each declared attacker's power was
counted against the shared threat model's read of the attacker's
opponents at the start of its turn:

1. **Free damage went to the weakest seat.** An ordinary attack (not a
   race, an attrition plan or an all-in) was priced at the flat
   `DamageToOpponent` whoever it hit, so an unblocked swing at the seat
   with the emptiest board outbid an attack on the seat running away
   with the game. In the 72 logged games a third of ordinary attacking
   power (33%) went at the seat the model read as the weakest, and the
   eventual winner took 12% of the power the other seats attacked with.
   `ThreatWeightedAttacks` (`threatDamageScale`, kept) prices that
   damage by the defender's share of the opponents' threat.
2. **The leader read.** `Weights.Threat` adds a premium for life already
   lost and counts lands as board, so it disagreed with the threat
   model about the leader in 34 of 405 turn snapshots (8%). Ranking the
   opponents by the model (dropped, below) moved the focus and the order
   a race tries the seats in, but not toward the leader: in 24 logged
   table-A games of a build with it on, races put 32% of their power on
   the leader, against 45% on develop.
3. **The archenemy.** The seat that first led every opponent by the
   model's margin of 8 won 19 of the 71 logged games it happened in. A
   reserve kept home while the bot was that seat (dropped, below) did
   not change the win rate.
4. **Checked and left alone.** Eliminations fall on the weakest seat:
   19 of the 21 in the first 12 logs were of a seat not leading the
   model at the start of its last round. Of the player-choice prompts
   this pass's brief names ("choose an opponent", votes, gifts, goad),
   only votes came up: six ballots in the 144 logged games
   of both builds, each for the most valuable permanent an opponent
   controlled. Too few to measure, so nothing changed.

Head to head, the change against the same build with it off, two seats
each, both seat orders (`on,off,on,off` and `off,on,off,on`) on each of
the three tables:

| Change | Seeds | Games | Wins on / off (of seat-games) | Direct measure |
|---|---|---:|---|---|
| `ThreatWeightedAttacks` (kept) | 2000–2047 | 288 | 145 / 143 of 576: 25.2% (21.8–28.9) vs 24.8% (21.5–28.5) | 72 logged games, all four seats on one build, against develop: ordinary attacking power at the weakest seat 24% vs 33% (change −9 points, bootstrap 95% CI −16.5 to −0.9 over games), at the leader 56% vs 52% (CI −3 to +12) |
| opponents ranked by the threat model (dropped) | 2000–2047 | 288 | 147 / 141 of 576: 25.5% (22.1–29.2) vs 24.5% (21.1–28.2) | leader disagrees with `Weights.Threat` in 8% of turns; races at the leader 32% vs 45% on table A |
| archenemy reserve (dropped) | 2000–2047, 3000–3047 | 576 | 291 / 285 of 1152: 25.3% vs 24.7% (batches 150 / 138, 141 / 147) | first archenemy won 25 of 71 logged games vs 19 of 71 (with the ranking on as well) |

`ThreatWeightedAttacks` does not move the win rate beyond noise. It is
kept because it moves its direct measure beyond noise at no measurable
cost: free damage no longer flows to the seat that threatens nobody.
`heuristic-nothreatdamage` seats today's heuristic with it off. The
ranking failed its own measure, and the reserve was level over two
batches; both were removed rather than shipped off. Ranking by the
model also broke `TestAggressionStaysOnATargetItIsActuallyKilling` while
the model still weighed life: the seat being damaged dropped down the
ranking and the focus moved every turn. That is why the model's life
weight is zero. Reports and decision logs stayed on the cloud machine.
