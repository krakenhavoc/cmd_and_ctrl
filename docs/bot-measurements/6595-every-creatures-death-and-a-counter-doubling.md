# Every creature's death and a counter doubling (#6595, S75)

Gruul-counters' `never` list carried Bristly Bill, Spine Sower's
doubling ("{3}{G}{G}: Double the number of +1/+1 counters on each
creature you control"): 45 windows in 24 logged games, taken in none,
priced at the flat activation price whatever the board held. It now
declares `doubles_team_counters` and is priced by the counters it puts
(`Config.PriceTeamCounters`). Blood Artist, Falkenrath Noble and Syr
Konrad declare `death_payoff_any_creature`, and their drain yields and
Sanguine Bond's count the opponents' creatures expected to die
(`Config.DeathsAnyCreature`). `heuristic-noengines6` seats both off.
See [bot.md](../bot.md#every-creatures-death-and-a-counter-doubling-6595-s75).

Measured on develop `3b2996c94` plus this change, 2026-12-16 UTC, decks
from the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened, lockstep, turn budget 60, Wilson 95% intervals:

| run | seeds | games | result |
|---|---|---:|---|
| head to head, `boteval strength --baseline heuristic-noengines6` | 1000–1031 | 192 | 97 / 95, 50.5% (43.5–57.5), Elo +4 (−45 to +53); same policy won both seatings in 1 deal pair (current), 95 split |
| `boteval strength --seeds 24`, this change against the pin | 1000–1023 | 144 | 80 / 64, 55.6% (47.4–63.4), Elo +39 (−18 to +96); pairs 15 current, 7 pinned, 50 split |
| `boteval strength --seeds 24`, develop against the pin, same deals | 1000–1023 | 144 | 82 / 62, 56.9% (48.8–64.7), Elo +49 (−8 to +106); pairs 16 current, 6 pinned, 50 split |

No stall in any run. Against the pin the change is two games below
develop on the same deals, inside the noise the head to head measures
directly. The suite is 323 of 355 (judged 64 of 96) for both, with no
new miss, the pin 222.

Cards, from two 24-game arena runs on table C (seed 9300, rotation,
lockstep), one with each policy holding gruul-counters, and two on
table A (seed 9100) with each holding mono-black-aristocrats: games used
of games offered.

| card | `heuristic` | `heuristic-noengines6` |
|---|---:|---:|
| Bristly Bill's doubling (activate) | 2 of 3 | 0 of 3 |
| Branching Evolution | 3 of 4 | 2 of 3 |
| Sanguine Bond | 3 of 10 | 3 of 10 |

Bristly Bill leaves gruul-counters' `never` list. Its other entries are
right as they stand: Evolution Witness's and Incubation Druid's adapt
does nothing on a creature that already has a +1/+1 counter, which
Grumgully gives every creature as it enters; Benevolent Hydra's row
moves a counter it already has. Sanguine Bond does not move: in most of
its windows no drain is on the battlefield, and the opponents' deaths
add little to the few it sees.
