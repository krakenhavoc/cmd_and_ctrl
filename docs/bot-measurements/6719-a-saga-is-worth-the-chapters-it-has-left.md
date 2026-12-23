# A Saga is worth the chapters it has left (#6719, S75)

`Config.PriceSagaChapters` (`saga_chapters.go`, described in
[bot.md](../bot.md)) prices removal at an opposing noncreature Saga at the
share of its chapters still to come. Off, the arena's
`heuristic-wholesagas`.

`judged-b602e94c-920-s3` (Loran destroys The Mending of Dominaria at lore
1 of 3, 3.44, over Guardian Project, 3.04) passes and leaves
`known-misses.txt`: the Saga is now 2.29. `TestLoranSkipsASagaWithChaptersSpent`
reproduces the old pick, and `TestSagaShareLeft` covers lore 0 to 3, a
Saga creature and a Saga that transforms.

| measurement | tables | seeds | games | result |
|---|---|---|---:|---|
| head to head against `heuristic-wholesagas` | precon OTC, DSC, LCC (the precons with a Saga) | 136100–136107 | 48 | 24 / 48, 50.0% (36.4–63.6), Elo +0; every deal split |
| against the pin | precon | 136200–136203 | 48 | see the combat-doom table above: the same winner as develop in all 48 games |

Sagas are rare targets in these games, so they cannot tell the change
from noise. It is kept because it removes a clearly wrong pick. With the
combat-doom change below it, the suite goes from 1017 to 1018 of 1143,
with no new miss.
