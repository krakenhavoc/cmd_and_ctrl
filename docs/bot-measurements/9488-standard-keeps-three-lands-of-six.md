# #9488: a six-card Standard keep wants three lands (bot267)

`Config.OpeningLandsWithoutCommander`, `opening_bottom.go`. The setting is
1v1 Standard (60 cards, 20 life, no free mulligan) on the two curated
Standard decks, `standard-goblin-rush` and `standard-overgrowth`, with both
mirrors and the cross pairing. Base: develop `a08e31ccb`. Card data comes
from the `work/s82-cards` dump, with `reversible_card` flattened and
art-series rows dropped.

## The audit

`TestMulliganAudit` with `MULLAUDIT_TABLES=standard` (added here):
`MULLAUDIT_SEED=2670000 MULLAUDIT_GAMES=120`. That is 288 base games and
576 seats, plus 427 counterfactual replays. Each replay forces one window
the other way: a mulligan is kept, or a marginal keep (two or fewer lands,
five or more, or nothing castable by three mana) is mulliganed.

| window (seven seen) | n | won as the bot chose | won forced the other way |
|---|---|---|---|
| two lands, kept | 204 | 102 | 78 |
| five lands, kept | 24 | 15 | 6 |
| one land, mulliganed to six | 151 | 61 | 53 |
| no land, mulliganed to six | 13 | 7 | 1 |
| one land, mulliganed to five | 23 | 8 | 10 |
| six lands, mulliganed to six | 7 | 1 | 2 |

The keep rule's land count and curve hold up in Standard, so it is left
alone. The London bottom pick was the clearly wrong decision. With
`openingLandsWanted`'s four lands for a six-card keep (the fourth is the
commander's), seed 268009 kept four Mountains and two two-drops and
bottomed Boltwave.

## Measurement

| run | seeds | games | result |
|---|---|---|---|
| bottom picks changed, same audit replayed on the branch | 2670000–2672119 | 720 seats | 20 picks changed, each now a land for a spell; those seats won 8 before and 7 after |
| head to head, heuristic vs `heuristic-without:OpeningLandsWithoutCommander`, Standard, 20 life, lockstep, each deal 4 games (each side on each deck, each seating) | 240000–240079 | 956 decided (4 undecided) | 479 / 956, 50.1% (46.9–53.3), Elo +1; deals 1 / 0 / 239 split |
| `boteval strength --tables curated --seeds 4` against the pin `7f9090ce8b6f` (Commander, where the switch does nothing) | default | 24 | 14 / 24, 58.3% (38.8–75.5), Elo +58; pairs 3 / 1 / 8 |
| strength suite | | 2964 | 2775 on, 2775 off, with no position changed |

The games can't tell the fix from noise, since it fires in about 3% of
Standard seats. It is kept because it removes a clearly wrong decision
with no regression.
