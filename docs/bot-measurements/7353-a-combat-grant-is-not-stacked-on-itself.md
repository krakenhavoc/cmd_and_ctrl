# A combat grant is not stacked on itself (#7353, S75)

`Config.GrantsOnStack` (`own_stack.go`) prices an activation of a row
with no picks that declares only a combat grant below a pass while the
bot's own activation of the same row of the same source is on the stack:
a keyword does not stack. Found by data36 (#3615): seed 836904 B, turn 9,
Aethersphere Harvester's "Pay {E}: This Vehicle gains lifelink until end
of turn" went 26 times in one declare-attackers step, and the 26
resolutions then tripped the CR 732 loop breaker and stalled the table
(the engine half is #7354). Off is `heuristic-restackgrants`.

Measured on develop `9f9f2949a` (roll-up 40). Decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened;
tapaudit11's 40-card `ta11c-*` cube decks (`work/tapaudit11-probe`) built
into the measuring binary only. Lockstep, rotation, `BlockGrace` off,
turn budget 60.

| run | games | result |
|---|---:|---|
| head to head against `heuristic-restackgrants`, three tables holding m3c-creative-energy (ta11c-08-wr, m3c-creative-energy, ta11c-19-urg, mkc-blame-game; the four M3C precons; m3c-creative-energy, lcc-blood-rites, otc-most-wanted, dsc-death-toll), seeds 837900–837907, 838200–838207, 838300–838307 | 48 | 24 / 24, 50.0% (36.4–63.6); pairs 0 / 0 / 24 split |
| against the pin, data36's 12 tables (precon, cube, mixed), seeds 836000 + 100·table + 0–7, branch | 192 | 121 / 71, 63.0% (56.0–69.5), Elo +93; develop 120 / 71 / 1 (the stall). 191 of 192 games the same winner on the same turn; 836904 B no longer stalls and today's bot wins it |
| `boteval strength --seeds 8`, branch and develop | 48 | 30 / 18 on both, 62.5% (48.4–74.8), Elo +89; pairs 7 / 1 / 16; all 48 games the same winner on the same turn |

The suite is 1450 / 1705 on both (pin 579), with no new miss.
`TestALifelinkGrantIsNotStackedOnItself` fails with the switch off;
`TestTheFirstLifelinkGrantIsStillPriced` checks that an empty stack,
another permanent's item, an opponent's item and a row that also pumps
are priced as before.
