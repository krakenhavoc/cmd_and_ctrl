# A planeswalker lands with its sweep (#7633, S75)

`Config.PriceLandingSweep` (`landing_sweep.go`): a planeswalker's cast counts a
sweep it can make the turn it lands and survive (ADR 0126, amendment of
2026-12-24). `judged-bd926ae1-1304-s2` passes: Elspeth, Sun's Champion goes from
+4.60 to +12.60.

| measurement (develop `2e34ff8ee` plus #7748's c2-n batch) | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-without:PriceLandingSweep`, mono-white-weenie, mono-green-stompy, atraxa-superfriends, wubrg-dragons | 9100–9123 | 48 | 24 / 24, 50.0% (36.4–63.6), pairs 0 / 0 / 24 split |
| the same, mono-white-weenie, simic-ramp, atraxa-superfriends, gruul-counters | 9100–9123 | 48 | 23 / 25, 47.9% (34.5–61.7), pairs 0 / 1 / 23 split |
| strength suite, on against off | | 2664 positions | 2233 against 2232, one decision changed, no new miss |

The two decks holding these walkers are mono-white-weenie (Elspeth) and
atraxa-superfriends (Elspeth, The Eternal Wanderer, Liliana, Death's Majesty).

**How often it matters.** In the 96 games the switch-on seats made 963 decisions
with a sweep worth something in hand. Replaying each with the switch off changed
7. In 6 of those the walker made the sweep the turn it landed.

**The seventh** (seed 9112, turn 9) is not the switch's price. The Eternal
Wanderer's −4 was worth +41.07 at the cast and in play, but its +1 at Elesh Norn,
Grand Cenobite was priced +45.69, as if a creature that returns at its owner's
next end step were gone for good.

What the games cannot show: 47 of 96 is no measurable difference, and a small
gain or loss could hide in it. The change is kept for the judged decision and the
six sweeps.
