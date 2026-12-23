# The swing that kills goes before a sweep (#6724, S75)

The missed-kill scan of [A damage amplifier](6638-a-damage-amplifier.md)
found two misses in games today's heuristic lost to the pin. Both were
a sweep cast in the first main phase while the all-in swing already
killed a seat: Wrath of God with three attackers facing a seat at 4 and
no blockers (curated A, seed 1018, first seating), and an overloaded
Vandalblast whose Hangarback Walker left four flying Thopters to block
a swing that had killed a seat at 23 (C 1020, second seating).
`Config.SweepAfterKill` (bot.md
[The swing that kills goes before a sweep](../bot.md#the-swing-that-kills-goes-before-a-sweep-6724-s75))
takes the first. The second is a sweep that spares the bot's creatures.
The rule leaves it alone, because the Thopters a dying Hangarback makes
are not modelled. `sweep-after-kill-5b1f250e-1133-s0` is the logged
Wrath of God window. It passes with the change and fails without it.
A first version deferred any sweep. It missed two gated positions,
Olivia's Wrath sparing the Vampires and Austere Command's noncreature
modes, so a sweep is now deferred only when the swing after it kills
fewer seats.

Measured on develop `fc6fbe719` plus #6638's and #6610's slices and this
change, 2026-12-18 UTC, curated tables, seeds 1000–1023, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened,
lockstep, rotation, Wilson 95% intervals, no stalls:

| run | games | result | deal pairs won both ways |
|---|---:|---|---|
| head to head against `heuristic-sweepfirst` | 144 | 72 / 72, 50.0% (41.9–58.1), Elo +0 | 0 / 0, 72 split |
| against the pin, with the three slices | 144 | 87 / 57, 60.4% (52.3–68.0), Elo +73 | 19 / 4 |
| against the pin, develop's behaviour (`heuristic-noamplifiers` before the slices) | 144 | 86 / 58, 59.7% (51.6–67.4), Elo +68 | 18 / 4 |
| strength suite | 899 positions | 732 (+1, the new position; no other change), the pin 422 | |

The head to head is a mirror: no deal between the two builds turned on
the rule. Against the pin, 3 of 144 games differ from develop's
behaviour, and A 1018's first seating, the Wrath of God game, turns
from a loss into a win.

| missed kills, same scan, against the pin | heuristic: all games | heuristic: in games it lost | pin: all games |
|---|---:|---:|---:|
| develop's behaviour | 9 | 2 | 25 |
| with the three slices | 8 | 1 | 27 |

The one left in a lost game is the Vandalblast window.
