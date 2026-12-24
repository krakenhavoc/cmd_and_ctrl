# Enter triggers that need a creature type (#7317, S75)

`Config.PriceTypedEnterTriggers` (`typed_enter_triggers.go`) follows
[`PriceCastEnterPayoffs`](7317-a-creature-spell-fires-the-bots-own-enter-triggers.md):
a creature cast is also worth the bot's own rows that need a type the card
has, a steal until end of turn included. `creature_enter_payoff` gained
`creature_subtype`, declared on Coercive Recruiter, Gemcutter Buccaneer,
Bishop of Wings, Bloomvine Regent, Woodland Liege and Youthful Valkyrie.
`heuristic-without:PriceTypedEnterTriggers` seats the switch off.

**Strength suite.** 2189 of 2639; the pin passes 787. One position newly
passes, `judged-7edad8b7-1886-s0` (Gemcutter Buccaneer beside Coercive
Recruiter), and none is lost. `TestGemcutterStealsNecrogoyfPosition` shows it
failing with the switch off. The 40 frozen views that hold a declared card
carry the field, as a live view does.

**Head to head.** Tables of lcc-ahoy-mateys, lcc-veloci-ramp-tor,
mono-red-aggro and lcc-explorers-of-the-deep, lockstep, rotation, block
grace 0, turn budget 60. Each deal was played twice, the switch on the first
and third decks and then on the second and fourth. No stalls. Wilson 95%
intervals.

| run | seeds | games | switch on won | deals: won both / lost both / split |
|---|---|---:|---|---|
| this change, on the S75 batch branch at `8cf2f9f37` | 7317000–7317023 | 48 | 24, 50.0% (36.4–63.6) | 0 / 0 / 24 |
| before the rework, on develop `639a9ca08` | 7317000–7317047 | 96 | 47, 49.0% (39.2–58.8) | 3 / 4 / 41 |

The second row is an earlier version whose one switch also priced the
untyped rows, now `PriceCastEnterPayoffs`; it does not measure this switch
alone. In this change's run every deal was won by the same side of the table
in both seatings, so the games show no gain and no loss. It is kept for the
judged window, a clearly wrong cast, with no strength position lost.
