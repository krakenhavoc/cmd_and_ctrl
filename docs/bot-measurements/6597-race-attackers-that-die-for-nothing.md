# Race attackers that die for nothing (#6597, S75)

The two-turn race ranked the swings that qualify by the damage the
defender cannot avoid now (#2400), so it added every small creature
that made NOW a point bigger, and the defender's untapped creatures
ate the ones they kill and survive. `RaceSparesFreeKills` ranks those
swings by the free kills they offer first (see
[bot.md](../bot.md#the-race-stops-once-it-qualifies-6597-s75)). All runs:
develop `ad5fc7925`, four seats, `--rotate --lockstep --block-grace 0`,
turn budget 60, 2026-12-14 UTC, the dump from `work/s82-cards` with its
35 `reversible_card` printings flattened to their front face.

**Direct measure.** 30 games, all four seats on one build, 10 on each
curated table (seeds 9100–9109, 9200–9209, 9300–9309), decision logs
in mode `all`. Each attack decision is classed by its reason; a blocked
attacker is a free kill when it is gone from the battlefield after
combat and every creature that blocked it is not.

| reason | build | attackers | blocked | free kills | trades | attacker won | neither died |
|---|---|---:|---:|---:|---:|---:|---:|
| two-turn race | develop | 301 | 78 | 8 | 6 | 20 | 41 |
| two-turn race | change | 244 | 52 | **0** | 6 | 17 | 26 |
| all-in for the kill | develop | 202 | 55 | 2 | 5 | 12 | 23 |
| all-in for the kill | change | 232 | 58 | 2 | 5 | 11 | 28 |

The issue counted 26 free kills of 78 blocked race attackers on the
same games. It defined a death differently. By the board after combat
there were 8. The all-in had 2 free kills in 55 blocks, both in swings
that killed. It was left alone.

**Games.** `boteval strength`, curated tables, 144 games each:

| run | seeds | result |
|---|---|---|
| head to head, `heuristic` vs `heuristic-racespendsfree` | 2000–2023 | 72 / 72, 50.0% (41.9–58.1), Elo +0 (−56 to +56); 68 of 72 deal pairs split |
| `heuristic` vs `heuristic-pinned`, the change | 1000–1023 | 70 / 74, 48.6% (40.6–56.7), Elo −10 (−66 to +47) |
| `heuristic` vs `heuristic-pinned`, develop | 1000–1023 | 72 / 72, 50.0% (41.9–58.1), Elo +0 (−56 to +56) |

Three strength positions (`race-free-kill-*`, tags `combat`, `attack`)
are from the develop logs: the two Soldier windows and the Tireless
Provisioner window. Each rejects the attack that died for free and
accepts the pass and every other attack. Today's heuristic passes all
three and the pin none: the suite is 229 of 246, the pin 202. The
change is kept on the bar earlier passes used: it removes a waste you
can measure (8 to 0) and costs nothing measurable.
