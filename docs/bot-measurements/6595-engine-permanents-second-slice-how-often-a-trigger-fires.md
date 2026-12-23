# Engine permanents, second slice: how often a trigger fires (#6595, S75)

The other six never-cast engines needed the catalog to say what they
produce per turn. A triggered row now declares how often it fires
(`fires`: `your_upkeep`, `opponent_draw`, `combat_damage_to_player`,
`creature_enters`, `life_gain`) beside what one firing does, and two
card statics declare +1/+1 counter doubling and riot's counter
([ADR 0241](../decisions/0241-how-often-a-trigger-fires.md)).
`engine_yield.go` (`Config.PriceEngineYield`) adds to the cast what one
firing does times the firings expected over the bot's next two turns,
as `landfallCastValue` does for landfall. Declared on Smothering Tithe,
Thopter Spy Network, Tribute to the World Tree, Sanguine Bond (and every
row of `WheneverYouGainLifeTargetOpponentLosesThatMuch`), Branching
Evolution, Doubling Season and Rhythm of the Wild. `heuristic-noyield`
seats today's heuristic with it off. The unit tests in
`engine_yield_test.go` include the issue's window: Branching Evolution
was priced 0.30 against Ivy Lane Denizen's 1.82 with two counter
creatures in hand, and is 7.55 now.

Measured on develop `43f689f79`, dump from `work/s82-cards` with its 35
`reversible_card` printings flattened, lockstep, turn budget 60,
`--block-grace 0`, Wilson 95% intervals over decided games:

| run | seeds | games | result |
|---|---|---:|---|
| head to head, `boteval strength --baseline heuristic-noyield` | 2000–2023 | 144 | 73 / 71, 50.7% (42.6–58.7), Elo +5 (−52 to +61); same policy won both seatings in 5 deal pairs (3 current, 2 baseline), 67 split |
| `boteval strength --seeds 24`, this change against the pin | 1000–1023 | 144 | 79 / 65, 54.9% (46.7–62.8), Elo +34 (−23 to +91); pairs 16 current, 9 pinned, 47 split |
| `boteval strength --seeds 24`, develop against the pin, same deals | 1000–1023 | 144 | 80 / 64, 55.6% (47.4–63.4), Elo +39 (−18 to +96); pairs 15 current, 7 pinned, 50 split |

No stall in any run. The strength suite is 275 of 309 for both (the pin
214). Neither game difference is detectable, as expected of seven cards
in five decks. The change is kept on the bar earlier passes used: it
removes a misprice you can measure (Smothering Tithe cast in 19 of 20
games offered against 9 of 16) and costs nothing measurable.

Cards, from six arena runs (each curated table, seeds 9100, 9200 and
9300, 24 games, two `heuristic` and two `heuristic-noyield` chairs, then
the same with the chairs swapped so each policy holds every deck): games
cast of games offered.

| card | `heuristic` | `heuristic-noyield` |
|---|---:|---:|
| Smothering Tithe (esper, weenie, voltron, orzhov) | 19 of 20 | 9 of 16 |
| Thopter Spy Network | 7 of 8 | 5 of 7 |
| Branching Evolution | 3 of 6 | 2 of 6 |
| Rhythm of the Wild | 5 of 5 | 4 of 5 |
| Tribute to the World Tree | 2 of 2 | 2 of 2 |
| Doubling Season | 2 of 4 | 3 of 5 |
| Sanguine Bond | 1 of 9 | 1 of 9 |

Develop already casts several of these more often than the issue's
round-3 logs did. Sanguine Bond does not move: mono-black-aristocrats
gains its life from death payoffs (Blood Artist, Falkenrath Noble,
Bastion of Remembrance), whose rows declare `death_payoff` and not the
life they gain, so the yield counts no life-gain events in that deck.
