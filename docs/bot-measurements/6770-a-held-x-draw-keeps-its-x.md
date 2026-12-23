# A held X draw keeps its X (#6770, draws2)

`Config.InstantKeepsHeldX` (`held_xdraw.go`, `heuristic-instantshrinksx`
without it). Outside the bot's own main phase and the end step before its
turn, a cast, activation or mana sink waits when it would leave a draw
held for that end step (Pull from Tomorrow) a smaller X and the draw's
price falls by more than the spend is worth. The window is curated 150000,
game `2375e93c`, seat 0, round 9 (`judged-2375e93c-1835-s0`): Return of
the Wildspeaker's +3/+3 mode over one tapped Wurmcoil Engine in an
opponent's main phase took Pull from X=9 to X=3. Develop misses the
position; the pin passes it.

Measured 2026-12-22 UTC on develop `42a4048f4` plus the change, curated
table A (mono-red-aggro, simic-ramp, esper-control,
mono-black-aristocrats) unless noted, decks from the `work/s82-cards` dump
with its 35 `reversible_card` printings flattened, lockstep, rotation,
turn budget 60, `--block-grace 0`, Wilson 95% intervals, no stalls:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head against `heuristic-instantshrinksx`, both seatings | 151000–151047 | 96 | 48 / 48, 50.0% (40.2–59.8), Elo +0 | 0 / 0, 48 split |
| `boteval strength --seeds 8` against the pin, curated tables | 152000–152007 | 48 | 34 / 14, 70.8% (56.8–81.8), Elo +154 | 13 / 3, 8 split |
| the same, develop's binary | 152000–152007 | 48 | 34 / 14: every game the same winner, one a turn later | 13 / 3, 8 split |
| strength suite | | 1,144 positions | 1017 (develop 1016 of the same 1,144); `judged-2375e93c-1835-s0` passes, no new miss | |

All-heuristic self-play on table A, seeds 150000–150023 (24 games, decision
logs): the guard fired in 9 windows over 2 seat-games. In the deal above,
Pull from Tomorrow was cast for X=9 in the end step (develop: X=3). It did
not move the half-the-games bar of #6593: Pull from Tomorrow was cast in 6
of the 18 seat-games where it was offered, the same as develop. The head
to head is a mirror, so the switch is kept for the wrong decision it
removes, with no regression in games or the suite. #7155 is the cause
upstream of this window: the pump mode is priced at the generic floor.
