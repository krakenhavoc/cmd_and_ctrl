# Loyalty activations a turn lost (#8614, #8619)

`Config.LoyaltyOnOpponentsTurn` and `Config.CounterHoldActivatesLoyalty`, bot205,
develop `831d5b612` (roll-up 123) plus the branch, 2026-12-27 UTC, with the
`work/s82-cards` dump.

**Head to head.** Two seats of `heuristic` against two of
`heuristic-without:LoyaltyOnOpponentsTurn+CounterHoldActivatesLoyalty`, on the
bot205 audit's second table (`atraxa-superfriends`, `atraxa-superfriends`,
`azorius-counters`, `jund-landfall`). Each policy holds one Atraxa deck in every
game. That's 24 rotated, lockstep games on seeds 2052000–2052023 in each seating,
48 games in all:

| | games | new wins | old wins | new share | 95% CI | paired: new both / old both / split |
|---|---:|---:|---:|---:|---|---|
| both seatings | 48 | 27 | 21 | 56.2% | 42.3–69.3% | 5 / 2 / 17 |

There were no stalls and no games without a winner. The interval includes 50%, so the games show no measurable
change. The decision does show: the Atraxa seat with the switches activated a
loyalty ability 26.7 times a seat-game, against 23.5 without them (1281 against
1128 over 48 seat-games).

**Strength.** `boteval strength --tables curated --seeds 4 --parallel 1`
(`GOMAXPROCS=1`) against the pin `7f9090ce8b6f`: 15 / 24, 62.5% (42.7–78.8%), Elo
+89, pairs 4 / 1 / 7 split, 0 stalls. That's identical to develop `831d5b612` game
for game. The suite is 2755 / 2950 against develop's 2754, with 0 new misses. The
extra pass is `judged-4da4b9e3-908-s0` ("Use Teferi's +1 loot on an opponent's
turn for value and loyalty"), a known miss whose file this branch deletes.
