# A graveyard card by what it does when it comes back (#6699, S75)

`Config.PriceReturnedCards` ([bot.md](../bot.md#a-graveyard-card-by-what-it-does-when-it-comes-back-6699-s75))
needs `purpose` and `ability_rows` on every face-up graveyard card, so the
frozen positions that turn on one were given the fields a live view now
carries, computed from the catalog. Ten known misses pass:

| position | picks now | picked before |
|---|---|---|
| `judged-50d1e18c-2395-s0` | Gray Merchant of Asphodel | Massacre Wurm |
| `judged-4b0d0181-2537-s0` | Lumra, Bellow of the Woods | Six |
| `judged-28f751c7-627-s0` | Metamorphosis Fanatic | Ghalta, Stampede Tyrant |
| `judged-e650f24c-1411-s3` | Lumra, Bellow of the Woods | Carrion Feeder |
| `judged-26f227cd-1585-s2` | Fact or Fiction | Preordain |
| `judged-5f384b17-1019-s0` | Day of Judgment | Absorb |
| `judged-cd4b4f5e-1422-s3` | Infernal Grasp | Arc Trail |
| `judged-0ee25883-993-s0` | Intangible Virtue | Esper Sentinel |
| `judged-6bd493b4-1940-s3` | Titania, Protector of Argoth | Umbral Collar Zealot |
| `judged-a633373f-1468-s2` | Master of Etherium | Commander's Sphere |

The last three pass with the switch off too: the new fields and the
cards' declared return are enough. `TestReturnedCardPositions` pins all
ten. Two stay missed. In `judged-aa250e96-1445-s1` Knight of the White
Orchid's trigger counts though its condition fails, and in
`judged-b64d60fb-2001-s0` Cruel Celebrant (3.94) is just under Dusk
Legion Sergeant (4.10), because a drain counts the same against a seat
at 3 life as at 40.

## What the return does besides the card (#6699, S75)

`Config.DrainGainsLife`, `Config.PriceReturnLifeLoss` and
`Config.KeepReanimationTarget` ([bot.md](../bot.md#a-graveyard-card-by-what-it-does-when-it-comes-back-6699-s75)),
with the bot decks' own graveyard returns and enters removals now
declared. Five known misses pass once their frozen views carry the fields a
live view sends, and leave `known-misses.txt`: `judged-665e2286-3243-s3`
(which develop already gets right that way), `judged-f249941e-1682-s3`,
`judged-8cd73ef5-1598-s3`, `judged-ffa4b9db-1628-s1` and
`judged-fa1470af-983-s1`.

The views were refreshed as the `help-opp` re-capture was, additively, for
the 18 cards declared here and the three others those five turn on (Gray
Merchant of Asphodel, Meren of Clan Nel Toth, Metamorphosis Fanatic), in
all 681 suite positions whose copy lacked them. A permanent frozen with no ability
rows keeps none. The suite is 2053 of 2502 (pin 751). One position newly
misses and is listed: in `judged-b7662ab8-832-s1` the bot now sees Gray
Merchant's drain and casts it before Damnation. It does so with
`DrainGainsLife` off too.

`return_aftermath_test.go` pins each switch and its
nearest unchanged case.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-noreturnaftermath` (the three switches off) on two tables of reanimation decks (mono-black-aristocrats, golgari-reanimator, orzhov-aristocrats, mono-green-stompy; lcc-ahoy-mateys, lcc-blood-rites, golgari-reanimator, mono-black-aristocrats) | 7669900–7669907 | 32 | 16 / 32, 50.0% (33.6–66.4), Elo +0; pairs 0 / 0 / 16 split |
| head to head against `heuristic-noreturnedcards`, same tables | 7669950–7669957 | 32 | 17 / 32, 53.1% (36.4–69.1), Elo +22; pairs 1 / 0 / 15 split |

Both are noise. Both sides of each read the new declarations, so neither
run measures those alone.

**What it costs on the wire.** The seat view without its legal moves, as
compact JSON, over the 1,518 frozen strength positions with the fields
added to each graveyard card:

| views | before | after | added |
|---|---:|---:|---:|
| all, mean | 85,049 B | 86,592 B | 1,544 B (1.8%) |
| the tenth with the fullest graveyards (46 cards on average) | 118,198 B | 122,883 B | 4,685 B (4.0%) |
| the largest (108 graveyard cards, turn 15) | 143,186 B | 155,266 B | 12,080 B (8.4%) |

The WebSocket does not compress, so these are the bytes sent. Deflated,
the mean would grow from 13,859 to 14,196 B.

**Head to head** against `heuristic-noreturnedcards`, two seats each, 24
games a row, `--rotate --lockstep --block-grace 0`. The second pair of
rows replays the seeds of the first with the two contestants swapped.

| decks | seeds | seats start with | on | off |
|---|---|---|---:|---:|
| Golgari Reanimator ×2, Mono-Black Aristocrats ×2 | 699500–699523 | on | 5 | 19 |
| Esper Control ×2, Golgari Reanimator ×2 | 699600–699623 | on | 10 | 14 |
| as the first row | 699500–699523 | off | 17 | 7 |
| as the second row | 699600–699623 | off | 18 | 6 |
| all | | | 50 | 46 |

It is level (52.1%, 95% interval 42–62%), with no stalls. The first 48
games alone read 15–33, and that is the seating, not the switch.
Replaying their decisions with the switch both ways, a seat with it on
chose differently in only 11 games, which went 4–7; the other 37, played
the same either way, went 11–26. `--rotate` moves the seats but keeps who
sits after whom, so on a table of paired decks play both orders. The
switch is kept for the decisions it corrects, not for games won.

The games were played before a damage spell was capped at what its damage
kills. That cap touches only Diluvian Primordial's and Dire Fleet
Daredevil's picks, and neither is in these decks.
