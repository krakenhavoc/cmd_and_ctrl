# The all-in push sends the least power that kills (#6773, S75)

From the round-11 self-play scan (320 four-heuristic games on develop
`98c3df32e`, decks from the `work/s82-cards` dump): in D 13338 round 9
Yahenni (15/13) went alone at a seat on 2, where one 2/2 Vampire killed
it and the other 25 power killed the open seat on 24. The scan's check
for two open seats a split of the attackers kills found it 0.6 times per
100 games. `Config.PushLeastPower` (`push_least.go`) credits an attacker
in the push only with the damage the seat still needs; the strength
position `push-least-4bc42c9a-1852-s1` and `push_least_test.go` pin it.

Measured on develop `98c3df32e` plus the change, 2026-12-17 UTC, lockstep,
turn budget 60, Wilson 95% intervals:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head, `boteval strength --tables all --baseline heuristic-pushbiggest` | 1000–1007 | 80 | 38 / 40, 48.7% (37.9–59.6), Elo −9 (−85 to +68), 2 draws | 0 current, 1 other, 38 split, 1 with a draw |
| `boteval strength --seeds 8`, against the pin | 1000–1007 | 48 | 27 / 21, 56.2% (42.3–69.3), Elo +44 (−54 to +141) | 4 current, 1 pinned, 19 split |

The head to head is inside the noise, one deal apart. The change is kept
for the decision it fixes, with no regression in the games or the suite:
666 of 830 on develop `92e2f6c21` with the new position (665 without the
change), the pin 414.
