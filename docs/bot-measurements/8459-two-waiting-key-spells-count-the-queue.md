# Two waiting key spells count the queue (#8459, data108)

`Config.CounterWaitCountsQueue` (`counter_wary_queue.go`). Off:
`heuristic-without:CounterWaitCountsQueue`. Entry:
[`../bot/8459-two-waiting-key-spells-count-the-queue.md`](../bot/8459-two-waiting-key-spells-count-the-queue.md).

All runs are on develop `ed5de6668` (roll-up 110), with the flattened
`work/s82-cards` dump (35 `reversible_card` printings flattened, art-series rows
dropped), lockstep, turn budget 40, and Go 1.27.5.

| measure | develop | branch |
|---|---|---|
| the window: data108's seed 10810302, round 6, heuristic2, postcombat, 5 lands open | `hold Mist Dancer for a later turn` (+3.47 now, +3.82 a turn later): a pass, with Zegana also held | `Cast Zegana, Utopian Speaker now, it would wait two turns behind it` (+2.78 now, +2.66 two turns later) |
| replaying data108's table T3 (`lcc-explorers-of-the-deep, m3c-tricky-terrain, otc-grand-larceny, blc-peace-offering`, seeds 10810300–302, rotated) | — | the switch fired in that one window only. 10810300 and 10810301 ended the same (seat 3 and seat 0). In 10810302 the Hakbal seat had won on develop and lost on the branch (seat 0 won in round 15) |
| head to head, on vs off, both seatings: T3, seeds 10850000–007; `otc-quick-draw, dsc-miracle-worker, mkc-deep-clue-sea, m3c-creative-energy`, seeds 10850000–004, then 10850005–007 run as a one-table call (other deals) | — | **16 / 32, 50.0% (Wilson 33.6–66.4)**. Every deal was split (0 won by the same policy in both seatings) and 0 stalled |
| `boteval strength --tables curated --seeds 4 --seed 10860000` against the pin `7f9090ce8b6f` | 20 games before a worker restart cut the run: current won 15 | 20 of the same games: the same winner in all 20. Current won 16 of 21 |
| the last curated table again, seeds 10860002–003 (a one-table call, other deals) | current 1 / 4 | 1 / 4, the same game by game |
| strength suite | 2711 / 2908 | 2711 / 2908, 0 new misses |

**Why it is kept.** The games are noise, as expected, because the window is rare:
one in 24 four-seat games. The fix removes a clearly wrong decision, a whole turn's
mana left unused with two creatures in hand, and changes nothing else in the
games played, the strength games or the suite. One replayed game that went the
other way after the window says nothing about the change.

**What the games can't show.** Whether `counterWaitShare²` is the right two-turn
price. The test inherits ADR 0246's constants as they stand.
