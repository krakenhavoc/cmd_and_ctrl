# A land audit on the precon tables lands8 did not use (lands9, #7258, #7259, S75)

36 all-heuristic games: lcc (seeds 250000–250011), otc (250100–250107),
m3c (250200–250207) and mkc (250300–250307). Decision logs were `all`,
on develop `4c0cc390d` plus `feat/bot-r11-lands9-1`. The games had 643
land-drop windows with two or more different lands and 228 land choices,
125 of them library searches. The searches and drops held up. Three
classes were filed:

- #7258: a land given up was priced the same whatever colours it makes.
  Yuma sacrificed Rootbound Crag with four Forests out and {X}{R}{R} in
  hand (otc, seed 250104, seat 1, turn 11), and Annihilator picks did the
  same (m3c, seed 250207, seat 3, turn 6). Fixed by
  `Config.LandGiveUpColors` ([bot.md](../bot.md)).
- #7259: Aminatou's Augury's free land was declined twice (otc, seeds
  250107 and 250103, seat 1). Its prompt declared no destination, so the
  exile-put rule never read it. The prompt now declares
  `game.ChooseOntoBattlefield`, read through the existing
  `PriceExilePuts`.
- #7260 (open): Copy Land copies the first land offered (m3c, seed
  250201, seat 1, turn 7).

Tests: `TestYumaGivesUpAForestNotTheRedSource` and
`TestAGivenUpLandIsARedundantBasicNotTheRedSource` fail with the switch
off. `TestAuguryPutsTheFreeLand` fails without the declaration. Runs use
the same settings as #7249's section above.

| run | tables | seeds | games | result | deal pairs (on / off / split) |
|---|---|---|---:|---|---|
| head to head, `heuristic` vs `heuristic-landgiveupflat` | otc, m3c | 251000–251015 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0 | 0 / 0 / 32 |
| `heuristic` vs the pin | precon | 251600–251603 | 48 | 34 / 14, 70.8% (56.8–81.8), Elo +154 | |
| `heuristic-landgiveupflat` vs the pin, same deals | precon | 251600–251603 | 48 | 34 / 14; all 48 games identical | |
| strength suite | | | 1,638 positions | 1,368, as the base; the same misses | |

The games don't tell either change apart from noise. Both are kept for
the decisions they fix.
