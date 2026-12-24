# What a sweep gives back (#7682, S75)

`Config.PriceSweepReturns` (`sweep_returns.go`; off =
`heuristic-without:PriceSweepReturns`). A sweep that gives the players whose
permanents it takes something back now declares it (`sweep.returns`,
[protocol.md](../protocol.md)), and the price counts it. Oversimplify was
priced as a clean wipe, though each player gets a Fractal with the total
power of the creatures it exiled.

Declared, each against its oracle text: Oversimplify, Rampage of the Clans,
March of Souls, The Phasing of Zhalfir (chapter III), Mogg Infestation, Fade
from History, Martyr's Cry, Settle the Wreckage and an overloaded Winds of
Abandon, whose overload declared no sweep before. Fade from History's flat
`tokens: 1` is gone: its caster gets a Bear only with an artifact or
enchantment of their own, which `per_player` says.

`TestOversimplifyIsNoCleanWipe` fails with the switch off. In
`judged-bbfde25a-920-s3` the frozen view predates the field, so as captured it
stays a known miss. `TestOversimplify7682WithItsReturnsStamped` stamps the
declaration on its card: the bot then plays Island, and with the switch off it
does not.

Head to head, both seatings, lockstep, rotation, turn budget 60, Wilson 95%
intervals. blc-peace-offering is the one arena deck with a declaring card
(Oversimplify). The binary also held #7681's switch, on both sides.

| tables | seeds | games | result |
|---|---|---:|---|
| blc-peace-offering, simic-ramp, mardu-vampires, gruul-counters | 7682000–7682005 | 12 | 7 / 5 |
| blc-peace-offering, blc-animated-army, jund-landfall, orzhov-aristocrats | 7682000–7682005 | 12 | 6 / 6 |
| **both** | | 24 | **13 / 11, 54.2% (35.1–72.1), Elo +29; pairs 1 / 0 / 11 split** |

Strength suite: 2190 of 2639, with the same 449 known misses as before and no
new one. The games are within noise. The change is kept because it corrects
the judged board's play with no regression.
