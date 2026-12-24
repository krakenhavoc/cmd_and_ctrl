# A blocker of a flanking attacker fights at -1/-1 (#7141, S75)

`Config.BlockReadsFlanking` (`block_flanking.go`): `decideBlock` reads
each creature without flanking in front of a flanking attacker at the
-1/-1 it gets before damage (CR 702.25a), once per instance. Two judged
windows blocked Gustcloak Cavalier (2/2) for a kill that is not there:
Glamer Spinners (2/4) instead of killing Knight of Glory, and a 1/1
Goblin Army at 36 life as half of a double block by two 1/1s.
`judged-f00392f8-928-s3` and `judged-a36f079e-754-s3` pass and leave
`known-misses.txt`. `block_flanking_test.go` holds both windows, a
blocker big enough at -1/-1, a blocker with flanking, two instances, and
a chump that keeps the bot alive.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-without:BlockReadsFlanking` on two cube tables with Gustcloak Cavalier's ta11c-15-wbg (ta11c-09-ug, ta11c-10-wub, ta11c-15-wbg, ta11c-13-wrg; ta11c-14-wug, ta11c-15-wbg, ta11c-16-wur, ta11c-17-ubg), both seatings, rotated, lockstep | 7141000–7141015 | 64 | 32 / 64, 50.0% (38.1–61.9), Elo +0; pairs 0 / 0 / 32 split |
| `boteval strength --seeds 4` against the pin, develop `3fbdfe47d` then this branch | 7600000–7600003 | 24 | 17 / 24 on both, 70.8% (50.8–85.1), Elo +154; all 24 games the same winner on the same turn |

The suite is 2051 of 2502 (develop 2049, pin 750); no other position
changes. The games cannot tell it from noise: Gustcloak Cavalier is one
card in one of those decks, and the curated decks hold no flanking card.
It is kept because it removes a clearly wrong decision with no regression
in the games or the suite.
