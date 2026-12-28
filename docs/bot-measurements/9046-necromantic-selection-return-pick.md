# #9046: Necromantic Selection returns the best body (judged111, S75)

Necromantic Selection reads "Destroy all creatures, then return a
creature card put into a graveyard this way to the battlefield under your
control." Its return prompt declared no destination, and its candidates
sit in several graveyards. So no pick reader knew it, and every card was
the flat "choose cards" 0.50. The enumerator's first card stood:

- judged111 seed 11110502 round 8, seat 0: Tower Winder (1/1), over
  Endbringer (5/5), Amphin Mutineer, Ondu Spiritdancer and Sram;
- seed 11110506 round 15, seat 0: Cemetery Reaper (2/2), over Benthic
  Anomaly (9/10) and Drowner of Hope.

The change has two parts:

- **The catalog.** The prompt declares `Destination:
  game.ChooseOntoBattlefield`, as Barrowin of Clan Undurr's does. This
  changes nothing in the engine: the field only tells a chooser where the
  card goes.
- **The heuristic.** `Config.PricePutsFromAnyGraveyard`
  (`graveyard_put_any.go`) prices a battlefield-bound pick whose
  candidates are all in some player's graveyard by the permanent each
  named card becomes (`permanentValue`). A pick over the bot's own
  graveyard alone was already priced by `valueTakenFromGraveyard`.

## Replay

Table T5 (seeds 11110500–507) on the branch:

- At 11110502 round 8 the pick is Yuma, Proud Protector, a 6/6 commander
  taken from its owner, over Endbringer.
- At 11110506 round 15 it is Benthic Anomaly. That game ends in round 17,
  not 20, with the same winner.
- All 8 winners are the same as on develop.

## Measured

| run | result |
|---|---|
| head to head, `heuristic` × 2 against `heuristic-without:PricePutsFromAnyGraveyard` × 2, rotated, the T5 table, 12 deals × both seatings, seeds 90461000–011 | 12 / 24, 50.0% (Wilson 31.4–68.6%). Deals won by the switch in both seatings 0, by the old policy 0, split 12. 0 stalls |
| `boteval strength --tables curated --seeds 4` against the pin `7f9090ce8b6f` | 13 / 24 (54.2%, 35.1–72.1%, Elo +29), **the same 24 games as develop `8c7b8652a`** |
| strength suite | 2766 / 2958 on both (judged 2360 / 2552), 0 new misses |

Tests: `TestNecromanticSelectionReturnsTheBestBody` and
`TestNecromanticSelectionTakesAnOpponentsBody` (switch on and off).
