# An attack trigger's pump and seat (#7638, S75)

`Config.AttackPricesOwnPumps` (`attack_own_pump.go`) and `Config.SweepPicksSeat`
(`attack_sweep_seat.go`), see [bot.md](../bot.md). The three windows of #7638:

| window | why it missed | now |
|---|---|---|
| `judged-584f0a2c-1918-s3` | an attrition plan sent Malakir Bloodwitch alone; Edgar Markov was read as a 4/4 facing a 5/5 blocker, and his pump counted only in a kill check | passes: he attacks as a 5/5 first striker, +1.80 |
| `judged-eb7fca4d-1025-s3` | the frozen row predates `fires` and `defending_player` (declared under #7499), and a swing under way was finished first | the frozen copy still misses; with today's declaration set in the test it attacks heuristic0, +4.38 against +2.06 for the swing |
| `judged-bbcc57bb-1518-s3` | Bitter Work's draw row declares no purpose | still a miss; see below |

Bitter Work draws for each player attacked by a creature with power 4 or
greater. No `Fires` value says that: `you_attack` would pay for a 1/1's attack
and only once, and `creature_attacks` would pay for each creature. The
heuristic already prices a declared attack draw: with the row set to
`you_attack` and one draw in a trial run, the bot chose the judge's attack at
+1.00. A power floor and a per-player count on the row are the missing piece.

Suite: 2172 to 2173 of 2637, judged 1790 to 1791 of 2255, no new misses, and no
other listed miss changed its move.

| measurement | tables | seeds | games | result |
|---|---|---|---:|---|
| head to head against `heuristic-without:AttackPricesOwnPumps+SweepPicksSeat` | the Goreclaw table (mono-green-stompy, mono-white-weenie, boros-voltron, wubrg-dragons) | 1000–1011 | 24 | 12 / 24 |
| same | the Edgar Markov table (selesnya-tokens, azorius-counters, golgari-reanimator, mardu-vampires) | 1000–1011 | 24 | 13 / 24 |
| both | | | 48 | 25 / 48, 52% (Wilson 95% 38%–66%) |

The card data was the built-in decks' cards alone, fetched from Scryfall's API,
not the full bulk dump. Those two decks hold the only cards that declare a
self-attack team pump, and no deck here holds a Scalding Salamander, so the
games barely test `SweepPicksSeat`. In 17 of the 24 deals the two seatings
ended on the same turn with the winner swapped, as if the switches never
mattered. The games show no large loss and cannot show a gain.
