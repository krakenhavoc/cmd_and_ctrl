# March from Velis Vel's land type (#7442, data49)

data49 (cross-set precon tables, develop `2bdd60e58`): March from Velis
Vel's "choose a nonbasic land type" option pick was priced by no reader,
so every type scored 0 ("unrecognised choice") and the first, Cave, won.
In seed 7490507 B (`otc-quick-draw, m3c-tricky-terrain,
lcc-veloci-ramp-tor, mkc-deep-clue-sea`), on turn 11, today's
m3c-tricky-terrain seat controlled Urza's Mine, Urza's Tower and a Forest
with an everything counter. Cave animated the Forest alone; Urza's
animates all three. `Config.LandTypePickCountsOwn`
(`land_type_pick.go`) names the type the most of the bot's own lands
have. `heuristic-landtypefirst` seats the switch off.

`TestMarchNamesTheTypeOfTheMostLands` (the turn-11 board) fails with the
switch off. `TestMarchCountsAPowerPlant` checks that a Power-Plant stays
one word. The cast with no land of any nonbasic type (seed 7490216 B,
turn 4) is still priced as a plain `value` cast: the view carries no
oracle text for a card in hand, so that half of #7442 is left open.

Measured on develop `2bdd60e58` plus the change. Decks come from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened;
lockstep, rotation, `BlockGrace` off, turn budget 60, Wilson 95%
intervals:

| run | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-landtypefirst`: data49's two tricky-terrain tables and the M3C precon table, both seatings | 7491000 + 100·table + 0…15 | 96 | 49 / 47, 51.0% (41.2–60.8), Elo +7; pairs 1 / 0 / 47 split |
| data49's two tricky-terrain tables against the pin, branch against develop | 7490200 + 0…31, 7490500 + 0…31 | 128 | 81 / 47 on both; all 128 the same winner, 125 on the same turn |
| `boteval strength --seeds 8`, against the pin, branch and develop | 1000–1007 | 48 | 25 / 23, 52.1% (38.3–65.5), Elo +14, on both; pairs 5 / 4 / 15; all 48 the same winner on the same turn |

Strength suite: 1768 of 2105 on both, the pin 663, no new miss. The pick
is rare; the change is kept for the decision it fixes.
