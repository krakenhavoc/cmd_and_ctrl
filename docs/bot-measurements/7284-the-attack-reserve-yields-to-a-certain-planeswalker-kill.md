# The attack reserve yields to a certain planeswalker kill (#7284)

`Config.ReserveYieldsToWalkerKill` (`attack_reserve_walker.go`; off is
the arena's `heuristic-reserveoverwalkerkill`; see [bot.md](../bot.md)) is
for judged32's `judged-b48f7045-1194-s2`. At 11 life the bot kept
Malcolm, Keen-Eyed Navigator, its only creature, home while Elspeth,
Sun's Champion was on 1 loyalty behind a tapped board. The attack was
already priced at +2.69 with the crack-back charged; the flat reserve
skipped it first. The position passes and leaves `known-misses.txt`, and
no other position changes: 2053 of 2502 (develop 2052, pin 750).
`judged-61af93ae-1230-s3` (Kynaios) still passes and
`judged-d2b2ab61-871-s1` (Shredder) is still a known miss: the general
question is the owner's. `TestTheAttackReserveYieldsToACertainWalkerKill`
fails with the switch off, and holds the guards: a walker the hit does not
kill, an untapped flying blocker, and 10 life against a swing for 7.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-reserveoverwalkerkill`, three tables with planeswalkers (lcc-ahoy-mateys, jund-landfall, blc-peace-offering, mono-white-weenie; atraxa-superfriends, golgari-reanimator, jund-landfall, selesnya-tokens; otc-most-wanted, blc-family-matters, blc-squirreled-away, atraxa-superfriends), both seatings, rotated, lockstep | 1700000–1700007 | 48 | 23 / 23 and 2 draws, 50.0% (36.1–63.9), Elo +0; pairs 0 / 0 / 23 split and one drawn |

Every deal is an exact mirror, so the games show no gain and no loss: the
window is rare. The two draws are one deal, both seatings, that stalled at
turn 9 on a Liliana, Dreadhorde General choice with no legal move.
