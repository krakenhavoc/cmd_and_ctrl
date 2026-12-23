# Multiplayer combat: the all-in at one seat (#3615, S75)

A third baseline-and-diagnose pass, on the curated decks and aimed at
the four-player decisions the first two left alone: whom to attack, what
to keep home, the commander. The dump and the three tables are the
second pass's. All runs: develop `8274e3dec`, four seats, `--rotate
--lockstep`, turn budget 60, 2026-12-13 UTC. No game stalled, drew or
hit the turn budget.

Baseline and the branch, all four seats `heuristic`, seeds 1000–1047 on
each table (144 games, 48 seat-games per deck):

| Deck | Wins before | Wins after |
|---|---|---|
| mono-red-aggro | 23, 47.9% (34.5–61.7) | 21, 43.8% (30.7–57.7) |
| simic-ramp | 7, 14.6% (7.2–27.2) | 10, 20.8% (11.7–34.3) |
| esper-control | 9, 18.8% (10.2–31.9) | 8, 16.7% (8.7–29.6) |
| mono-black-aristocrats | 9, 18.8% (10.2–31.9) | 9, 18.8% (10.2–31.9) |
| mono-green-stompy | 7, 14.6% (7.2–27.2) | 6, 12.5% (5.9–24.7) |
| mono-white-weenie | 19, 39.6% (27.0–53.7) | 17, 35.4% (23.4–49.6) |
| boros-voltron | 16, 33.3% (21.7–47.5) | 18, 37.5% (25.2–51.6) |
| wubrg-dragons | 6, 12.5% (5.9–24.7) | 7, 14.6% (7.2–27.2) |
| mono-blue-artifacts | 4, 8.3% (3.3–19.6) | 6, 12.5% (5.9–24.7) |
| izzet-spellslinger | 10, 20.8% (11.7–34.3) | 10, 20.8% (11.7–34.3) |
| orzhov-aristocrats | 21, 43.8% (30.7–57.7) | 21, 43.8% (30.7–57.7) |
| gruul-counters | 13, 27.1% (16.6–41.0) | 11, 22.9% (13.3–36.5) |
| all | 144 of 576 | 144 of 576 |

With every seat on one policy the deck win rates move only against each
other, so the table measures the decks, not the policy. The other
numbers barely move: mean turns 10.99 and 10.96, stranded own turns 108
of 5337 (2.0%) and 108 of 5330 (2.0%), idle own turns 16.7% and 16.9%,
missed land drops on turns 2–4 189 of 1728 (10.9%) both times, 0.28
mulligans per keep, plan misses 101 of 1568 and 99 of 1568. The
baseline is the second pass's final run game for game, as a lockstep
run should be.

Decision logs of 24 baseline games (seeds 1000–1007 on each table) were
read for the costliest repeated four-player mistakes:

1. **The all-in sent everything.** `lethalPush` offered `LethalBonus`
   to every attacker at every seat the whole team could kill, and kept
   offering it after the attackers already declared made the kill sure.
   The logs had 50 all-in turns with 505 attackers in them, for 33
   kills, 12 of them by 10 or more life. Four creatures with 29 power
   went at a seat on 6 that the three fliers alone killed, and the bot,
   on 8, died the next turn to the crack-back the fourth, a ground
   creature, would have blocked; twelve attackers went at a seat on 4.
   When two seats could each be killed, both were offered the bonus and
   the attackers split. `TrimLethalPush` (`lethal_push.go`, kept).
2. **Too little kept home.** 17 of the 47 eliminations in the logs came
   in the round right after the seat made an ordinary attack: on 19
   life, it swung five small creatures at a tapped-out seat for
   "undefended" damage, kept one home under `ReserveLife`, and that seat
   swung six back at it. Holding home the creature whose absence lets
   every opponent's crack-back (the race's own estimate) reach the bot's
   life was measured and dropped (below).
3. **Not changed.** The commander was offered in 240 of the bot's own
   main-phase turns and cast in 120, which is the second pass's finding
   again; its change was measured and dropped there. One of the 47
   eliminations was by commander damage (6 of 105 in the first 35
   baseline games, all on table B), so attacks do not yet count commander
   damage toward a kill, but it is a rare route. Seventeen board wipes
   took 97 creatures, too few to measure over-extending into them.

Head to head, the change against the same build with it off, two seats
each, both seat orders on each table:

| Change | Seeds | Games | Wins on / off (of seat-games) | Direct measure, on / off |
|---|---|---:|---|---|
| `TrimLethalPush` (kept) | 2000–2023, 3000–3023, 4000–4023 | 432 | 229 / 203 of 864: 26.5% (23.7–29.5) vs 23.5% (20.8–26.4) | in the 24 logged games (seeds 1000–1007, all four seats on one build): attackers in all-in turns 222 vs 505 for the same 50 all-in turns and the same 33 kills; kills by 10 or more life 3 vs 12 |
| crack-back reserve on an ordinary attack (dropped) | 2000–2023 | 144 | 71 / 73 of 288: 24.7% (20.0–29.9) vs 25.3% (20.7–30.7) | eliminations in the round after an ordinary attack, in the same 24 logged games: 16 vs 15 |

The trim's batches went 79 / 65, 76 / 68 and 74 / 70: on top every
time, about 1.4 standard errors over all three, so not beyond noise.
It is kept on the bar the first two passes used, removing waste you can
measure at no measurable cost. The crack-back reserve was removed rather
than shipped off. `heuristic-nolethaltrim` seats today's heuristic with
the trim off. Reports and decision logs stayed on the cloud machine.
