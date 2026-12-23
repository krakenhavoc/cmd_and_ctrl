# An outlet that costs a little life, for a creature losing its combat (#6961, S75)

Round 15's mixed-table study (#3615) counted, for every combat, the
creatures each seat lost while a sacrifice outlet able to sacrifice them
was offered after blocks. Develop `89426c2cd`, today's heuristic against
`heuristic-pinned`, mixed tables M1–M8, seeds 38000–38712 (deals 0–12),
both seatings, 208 games. Of the creatures today's heuristic lost while
killing nothing, 24 of 31 were sacrificed first; 6 of the 7 left died
beside an untapped Warren Soultrader. A creature that traded was rightly
kept in combat (38 of 42).

`dyingAnywayEligible` refused any cost with life in it, so Soultrader's
"Pay 1 life, Sacrifice another creature: Create a Treasure token." was
held to the ordinary bar. `Config.DoomedLifeOutlets`
(`doomed_life_outlet.go`) lets at most 2 life through, none of it for a
Phyrexian symbol or a target tax, while the bot keeps 10 after paying;
the life is still priced. `heuristic-nodoomedlife` seats today's
heuristic without it. `TestSoultraderSacrificesTheChumpBlocker` fails
without the switch. Replaying seed 38102 against the switch off, the
doomed Meren goes to Soultrader for a Treasure (+0.73) rather than to
Carrion Feeder (+0.50).

| measurement | games | result |
|---|---:|---|
| `heuristic` vs `heuristic-nodoomedlife`, mixed tables M1, M2, M6, M7 (the ones holding Soultrader), seeds 42000–42615 (deals 0–15), both seatings | 128 | 64 / 64, 50.0% (41.5–58.5); every one of the 64 deals split |
| `boteval strength --seeds 8` against the pin, with the switch and with it off | 48 each | 34 / 14, 70.8% (56.8–81.8), Elo +154, both ways (pairs 10 / 0 / 14) |
| strength suite | 1010 positions | 831 with and without the switch |

The change wins no game it did not already win; it is kept because it
removes a clearly wrong decision with no regression in games or the suite.
