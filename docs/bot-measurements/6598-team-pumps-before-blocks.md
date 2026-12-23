# Team pumps before blocks (#6598, S75)

The bot activated Purphoros, God of the Forge's team pump in its first
main phase, before any attacker or blocker was declared.
`HoldTeamPumps` keeps a pump that grants no haste or evasion for after
the blocks (see [bot.md](../bot.md), "A team pump waits for the blocks").
All runs: develop `ad5fc7925`, four seats, `--rotate --lockstep
--block-grace 0`, turn budget 60, 2026-12-14 UTC, the dump from
`work/s82-cards` with its 35 `reversible_card` printings flattened.

**Direct measure.** The bot's own team-pump activations in 30 games,
all four seats on one build, 10 on each curated table (seeds
9100–9109, 9200–9209, 9300–9309), counted by step from the decision
logs:

| build | first main phase | declare attackers | declare blockers |
|---|---:|---:|---:|
| develop | 13 | 7 | 0 |
| change | 2 | 4 | 6 |

The two left in the first main phase each made a kill the attack
decision then took (+24.70 and +25.00, `LethalBonus`). The four in the
declare attackers step had attackers no untapped creature of the
defender could block, so showing the pump there costs nothing.

**Games.** `boteval strength`, curated tables:

| run | seeds | games | result |
|---|---|---:|---|
| head to head, `heuristic` vs `heuristic-pumpsearly` | 2000–2023 | 144 | 69 / 75, 47.9% (39.9–56.0), Elo −14 (−71 to +42); 69 of 72 deal pairs split |
| the same, second deal set | 3000–3023 | 144 (2 draws) | 72 / 70, 50.7% (42.6–58.8), Elo +5 (−52 to +62) |
| both | | 286 decided | 141 / 145, 49.3% (43.6–55.1), Elo −5 |
| vs `heuristic-pinned`, the change | 1000–1023 | 144 | 76 / 68, 52.8% (44.7–60.8), Elo +19 (−37 to +76) |
| vs `heuristic-pinned`, develop | 1000–1023 | 144 | 72 / 72, 50.0% (41.9–58.1), Elo +0 (−56 to +56) |

Three strength positions (`pump-before-blocks-*`, tags `combat`,
`attack`) are first-main-phase Purphoros pumps from the develop logs
(+0.90 and two at +1.50), none of which made a kill. Each rejects the
pump and accepts every other move. Today's heuristic passes all three
and the pin none: the suite was 229 of 246 on `ad5fc7925` with them,
and is 233 of 250 after #6597's three; the pin passes 202. The issue's +26.50 window is not among them. That pump made an
all-in lethal by the model's count, and the attack decision cannot
plan around a pump it would make later. The change is kept on the bar
earlier passes used: it removes a misplay you can measure (13 to 2)
and costs nothing measurable.
