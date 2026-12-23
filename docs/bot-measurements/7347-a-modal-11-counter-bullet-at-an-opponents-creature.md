# A modal +1/+1 counter bullet at an opponent's creature (#7347, S75)

data35 (cube 835104 A, turn 7, `ta11c-14-wug`): a modal spell's "Put a
+1/+1 counter on target creature." bullet declares no purpose, so its pick
was priced by `cardTargetValue` as removal. Dromoka's Command's sacrifice
plus the counter on pin11's Twinblade Assassins priced +9.35, against
+2.20 with the counter on the bot's own Undercover Crocodelf; the pin cast
the counter on the Assassins beside the fight, and the two traded.
`Config.CounterBulletIsGift` (`counter_bullets.go`) prices such a pick by
what the counters add to the creature's body: a gain at the bot's own
(times its counter doublers), the same as a loss at another player's,
with the removal price taken back. `heuristic-counterbulletflat` seats the
switch off.

`TestCounterBulletGoesOnTheBotsOwnCreature` (the 835104 board, with the
sacrifice line and with the fight line) fails with the switch off: the
sacrifice with the counter on the Assassins drops from +12.44 to +0.35,
and the same with the counter on the Crocodelf rises from +2.20 to +3.25.

Measured on develop `80a1b7bfc` plus the change, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened
and its art-series rows dropped, lockstep, rotation, `BlockGrace` off,
turn budget 60, Wilson 95% intervals:

| run | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-counterbulletflat`, the four BLC precons (three hold Rootcast Apprenticeship), both seatings | 914200–914215 | 32 | 17 / 15, 53.1% (36.4–69.1), Elo +22; pairs 2 / 1 / 13 split |
| `boteval strength --seeds 8`, against the pin | 1000–1007 | 48 | 29 / 19, 60.4% (46.3–73.0), Elo +73; pairs 7 / 2 / 15 |
| the same with `--current heuristic-counterbulletflat` | 1000–1007 | 48 | 29 / 19; all 48 games the same winner on the same turn |

Strength suite: 1483 of 1706 on both, the pin 582, no new miss. The bullet
is rare; the change is kept for the decision it fixes.
