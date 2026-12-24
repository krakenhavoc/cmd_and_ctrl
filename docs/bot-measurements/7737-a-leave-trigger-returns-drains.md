# A leave trigger's returns in the drain count (#7737)

`Config.DrainCountsReturns` (`server/internal/aiseat/heuristic/drain_returns.go`).
Reveillark's leave trigger now declares `fires` `self_leaves` and a
`graveyard_return` of two creature cards with `max_power` 2. With the switch
on, the death count (`death_drain.go`) adds the bot's graveyard creature
cards that the return can take as pending bodies. Each card counts once, and
drain payoffs come first. They join when their returner dies: its returns
times its death multiplier, so twice under Teysa. They die after it. A
returner dies first within its rank. A returned card's own return is not
counted, so the count always ends. Off is
`heuristic-without:DrainCountsReturns`.

## The window

`judged-ef0fdf40-1387-s3`: the bot now sacrifices Reveillark to Carrion
Feeder under Teysa. Blood Artist, Cruel Celebrant and Elas il-Kor come back
and drain heuristic0 out from 12. The frozen view predates two things: the
graveyard cards' ability rows (#6699) and Reveillark's declaration. So the
position stays in `known-misses.txt`. `suite/issue7737_test.go` stamps those
rows, and nothing else, with the purposes the catalog declares. With them the
position passes, and it misses with the switch off.

## Games

All games: develop `8e287ec66` (roll-up 63), lockstep, rotation, both seatings,
turn budget 40. Decks are dealt from the `work/s82-cards` dump, with its 35
`reversible_card` printings flattened.

| run | tables | seeds | games | current wins | share | 95% CI | pairs won both / split |
|---|---|---|---:|---:|---:|---|---|
| head to head, switch on vs off | curated tables 2 and 3 (mono-white-weenie and orzhov-aristocrats hold Reveillark) | 7737000–7737023 | 96 | 48 | 50.0% | 40.2–59.8% | 0 / 48 |
| `boteval strength --seeds 8` vs the pin, develop | curated | 1000–1007 | 48 | 32 | 66.7% | 52.5–78.3% | 16 / 8 |
| `boteval strength --seeds 8` vs the pin, this branch | curated | 1000–1007 | 48 | 32 | 66.7% | 52.5–78.3% | 16 / 8 |

Both runs show no change. The head to head is a mirror, and against the pin
all 48 games had the same winner on the same turn as develop. The strength
suite is 2362 / 2752 on both (pin 821), with no new miss.

## Why it is kept

A sacrifice of Reveillark with payoffs in the graveyard is rare, and no game
here reached one. The change removes a clearly wrong pass in the judged
window and loses nothing.
