# A cast the bot may make only this turn is not held for a later turn (#8253, data93)

data93 (#3615, round 11 A) played 24 all-heuristic four-seat precon games on
develop `da5d9c458` (roll-up 91 plus #8221), seeds 9393000 + 100·t + 0…7,
on three lineups none of data84–90 used:

- T1 `dsc-jump-scare, mkc-blame-game, lcc-explorers-of-the-deep, blc-squirreled-away`
- T2 `m3c-tricky-terrain, mkc-revenant-recon, otc-desert-bloom, dsc-miracle-worker`
- T3 `blc-family-matters, lcc-ahoy-mateys, m3c-creative-energy, otc-grand-larceny`

**The miss.** Three cards the bot could cast only that turn were held "for an
opponent's turn" and lost:

| seed, round, seat | grant | card held | price |
|---|---|---|---|
| 9393203 r7, seat 0 | Mission Briefing (cast from the graveyard this turn) | Ephara's Dispersal at Avenger of Zendikar | +12.52 |
| 9393300 r5, seat 3 | Nashi, Moon Sage's Scion (play from exile this turn, paying life) | Stroke of Midnight at Aetherstorm Roc | +8.36 |
| 9393101 r7, seat 1 | Aminatou's Augury (free casts from exile until end of turn) | Resculpt at Svyelun of Sea and Sky, for {0} | +5.72 |

The view stamps each card with `exile_play: {player: <bot>, until:
"end_of_turn"}`. That's true in the graveyard as well as in exile. #7269's
`castOfferedOnce` keeps the holds off a grant that closes on the next pass,
but not off one that closes at end of turn.

**The change.** `Config.TurnGrantsSkipHolds` (`turn_grant_hold.go`'s
`turnGrantEnds`; off is `heuristic-without:TurnGrantsSkipHolds`, in
`config_timing.go`). It is read at the top of `holdsRemovalUnless` (held
removal and #7084's chip hold), `holdsDraw` (the held end-step draw) and
`holdsFlash`. On the bot's own turn, with the stack empty, a cast under a
grant for the bot that ends this turn is not held, and the ordinary price
decides it. With the stack busy the hold can be waiting for the stack to
resolve, inside the turn. The first build missed that and failed the strength
suite's `judged-5b23f877-3098-s2`: Abrade from exile under an opponent's
Chain Reaction. On an opponent's turn, and for a grant that lasts past this
turn, nothing changes.

| run | result |
|---|---|
| unit test (`turn_grant_hold_test.go`) | the graveyard cast in the first main phase and the free exile cast in the second are cast with the switch on and held with it off. A `while_exiled` grant, an opponent's turn, and the bot's own spell on the stack keep the hold |
| replay of the three audit games (lockstep, rotation, `--block-grace 0`, turn budget 40) on the branch | each window now casts the card in its turn. 9393203: Ephara's Dispersal off Mission Briefing in round 7. That seat won as before, in 13 rounds instead of 15. 9393300: Stroke of Midnight, same winner and length. 9393101: Resculpt, same winner, 11 rounds instead of 9 |
| head to head, two `heuristic` against two `heuristic-without:TurnGrantsSkipHolds`, both seatings of each deal, no rotation, lockstep, `--block-grace 0`, turn budget 40, `GOMAXPROCS=1`, the three audit lineups, seeds 9393500–507, 9393600–607, 9393700–707 | on 24 / 48, 50.0% (Wilson 36.4–63.6). All 24 deals split, 0 stalls |
| `boteval strength --seeds 4` against the pin `7f9090ce8b6f`, branch and develop `da5d9c458` on the same machine | the same game for game: 15 / 24, 62.5% (42.7–78.8), Elo +89, pairs 5 (current 4, pin 1) / 7 split, 0 stalls |
| strength suite | 2630 / 2848 on both, 0 new misses |
| the same two runs after rebasing on develop `c07379fcd` (roll-up 92, #8022, #8249, #8257) | strength the same game for game again: 15 / 24, Elo +89. Suite 2644 / 2856 on both, 0 new misses |

The grants are rare: four windows in 24 games, and one of those (Dire Fleet
Daredevil, 9393204 round 8) was cast in the same turn's combat anyway. So the
head to head can't separate the two sides. The change is kept because it
removes a clearly wrong decision and regresses nothing.
