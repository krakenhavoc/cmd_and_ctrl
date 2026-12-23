# Attacks at an open seat (#6609, S75)

`Config.AttackOpenSeats` (see
[bot.md](../bot.md#an-attacker-goes-at-a-seat-it-connects-with-6609-s75)).
All runs: develop `43f689f79` plus the change, four seats, `--rotate
--lockstep`, turn budget 60, 2026-12-15 UTC, the dump from
`work/s82-cards` with its 35 `reversible_card` printings flattened to
their front face.

**Direct measure.** The issue's count on the issue's games: 42 games,
all four seats on one build, 14 on each curated table (seeds
9500–9513, 9600–9613, 9700–9713). Each attack the heuristic declared is
counted when its seat had an untapped creature while another legal
seat for that attacker had none (crude: it ignores evasion, and some of
those attacks were the race's or the kill's).

| build | attacks declared | at a seat with an untapped creature | … while another seat had none |
|---|---:|---:|---:|
| switch off (`heuristic-attackblocked`) | 1,642 | 1,234 | 335 (20.4%) |
| switch on | 1,718 | 1,200 | **187 (10.9%)** |

The issue counted 338 of 1,650 on develop `d5faa85a8`. What is left is
mostly the race and the all-in, which choose their own defender, and
evasive attackers the crude count does not see.

**Games.** `boteval strength`, curated tables, 144 games each:

| run | seeds | result |
|---|---|---|
| head to head, `heuristic` vs `heuristic-attackblocked` | 2000–2023 | 74 / 70, 51.4% (43.3–59.4), Elo +10 (−47 to +66); same policy won both seatings in 22 deals (12 current, 10 baseline), 50 split |
| `heuristic` vs `heuristic-pinned`, the change | 1000–1023 | 75 / 68 (1 draw), 52.4% (44.3–60.5), Elo +17 (−40 to +74); both seatings in 22 deals (13 current, 9 pinned) |

**Suite.** Six of the issue's seven judged windows now pass
(`judged-149f14e6-665-s2`, `-4da4b9e3-1469-s2`, `-9f13d674-400-s2`,
`-c592e9ab-1038-s1`, `-e972059b-1141-s3`, `-e972059b-940-s0`), and
their known-miss lines are gone: the suite is 281 of 309, the pin 214.
`judged-8a6f4471-1143-s0` still misses. Both seats there are open, and
the judge sends the Goblins at the one on 7 to set up a Purphoros kill
next turn, a lookahead the attack price does not make.

The games are noise, as every single pass has been. The change is kept
on the bar earlier passes used: it removes a mistake you can measure
(335 to 187) and costs nothing measurable.

**Second slice: next turn's kill and the race's seat.**
`Config.AttackTowardKill` and `Config.RaceBestSeat` (see
[bot.md](../bot.md#an-attacker-goes-at-a-seat-it-connects-with-6609-s75)).
All runs: develop `45c7c1bab` plus the change, four seats, `--rotate
--lockstep`, turn budget 60, 2026-12-15 UTC, the same flattened dump.

| run | seeds | result |
|---|---|---|
| head to head, both switches on against both off | 2000–2023 | 71 / 73, 49.3% (41.3–57.4), Elo −5 (−61 to +52); same policy won both seatings in 3 deals (1 current, 2 baseline), 69 split |
| `heuristic` vs `heuristic-pinned`, the change | 1000–1023 | 79 / 65, 54.9% (46.7–62.8), Elo +34 (−23 to +91); both seatings in 27 deals (17 current, 10 pinned) |

`judged-8a6f4471-1143-s0` now passes: the Goblins go at the seat on 7,
which one Purphoros pump and the Goblins and Patron of the Arts finish
next turn (reach 4). All seven of the issue's windows pass, and the
suite is 297 of 310 (judged 39 of 52; develop with #6629 296), the pin 214. The games are
noise; the change is kept for the judged mistake it removes, with no
regression.
