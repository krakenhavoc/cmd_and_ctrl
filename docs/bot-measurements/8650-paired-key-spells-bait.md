# Two waiting key spells that next turn pays for: the lesser goes now (#8650)

2026-12-27 UTC, develop `ad95f922e` (roll-up 128) plus the branch. Switch:
`Config.CounterWaitBaitsPair` (`counter_wary_queue.go`, read only with
#8459's `CounterWaitCountsQueue`). Card data: the `work/s82-cards` dump with
its `reversible_card` printings flattened.

## What changed

In bot213's seed 213003 (turn 11) esper-control had 11 lands, Sun Titan in
hand and Y'shtola, Night's Blessed in the command zone at six with one tax, and
a blue seat at 68% to hold a counter. Each would wait alone. `counterWary`
skipped Y'shtola as Sun Titan's bait because she costs as much, and
`counterQueueCast` let both wait because 12 mana next turn pays for both. The
turn's 11 mana went unused. Next turn the risk is the same, so one of them is
the bait either way. With the switch on, when the decision's key spell waits,
another key spell payable now would wait too, and next turn pays for both, the
lesser of the two by price is cast now as the other's bait.

## Games

| measurement | without the switch | with it |
|---|---|---|
| bot213's table (`simic-ramp, esper-control, mono-black-aristocrats, boros-voltron`), seeds 213000–003, decision log | — | the switch fires: "hold Consecrated Sphinx … next turn pays for both, so Cast Y'shtola, Night's Blessed from the command zone goes now as its bait (+4.84)" |
| head to head on bot213's table, two seats on and two off, then the seats swapped, seeds 21441000–015 | — | on 16 / 32 games (50.0%, Wilson 33.6–66.4); **16 of 16 deals identical in both seatings** |
| `boteval strength --seeds 4 --baseline heuristic-without:CounterWaitBaitsPair` | — | 12 / 24 (Elo +0, −136 to +136); all 12 pairs split by deck: no game changed |
| `boteval strength --seeds 4` against the pin `7f9090ce8b6f` | 14 / 24, Elo +58 | **identical game by game** (24 of 24) |
| strength suite | 2760 / 2956 | 2760 / 2956, 0 new misses |

The pair window is rare: two key spells in hand, a counter-holding seat, and
mana that pays for one now and both next turn. The games show the wasted turn
is gone and nothing else changed; they can't show a win-rate change.
