# The land drop before a hold (#6787, S75)

From the round-11 self-play scan (320 four-heuristic games on develop
`98c3df32e`, decks from the `work/s82-cards` dump): the bot passed main
phase 2 with a land drop on offer 2.5 times per 100 games, every time
because a hold for the end step turned the decision into a pass (Ancient
Stone Idol held six times on the mkc precon table, H 13700 round 12 with a
Mountain at +8.01 left in hand; a plan holding High Fae Trickster with an
Island in hand, D 13331 round 8). `Config.LandBeforeHold`
(`land_hold.go`) plays the land first; the strength positions
`land-hold-b30613e3-2211-s0` and `land-hold-4b293934-1285-s0` pin it.

Measured on develop `98c3df32e` plus the change, 2026-12-17 UTC, lockstep,
turn budget 60, Wilson 95% intervals:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head, `boteval strength --tables precon --baseline heuristic-holdland` | 1000–1011 | 72 | 35 / 35, 50.0% (38.6–61.4), Elo +0, 2 draws | none: 35 split, 1 with a draw |
| `boteval strength --seeds 8`, against the pin | 1000–1007 | 48 | 26 / 22, 54.2% (40.3–67.4), Elo +29 (−68 to +126) | 3 current, 1 pinned, 20 split |

The head to head is an exact mirror: no flash hold met an unplayed land on
these deals. The change is kept for the decision it fixes, with no
regression in the games or the suite: 667 of 831 on develop `92e2f6c21`
with the two new positions (665 without the change), the pin 414.
