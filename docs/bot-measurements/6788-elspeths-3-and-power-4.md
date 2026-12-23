# Elspeth's −3 and power 4 (#6788, S75)

`Config.PricePowerSweeps` and the `creatures_power_4_or_greater` sweep
class are described in [bot.md](../bot.md) ("Elspeth's −3 destroys only power
4 or more"). Found by #3615's round 11 (lost games on the wide tables): at
wide table D seed 9021 (first seating), turn 6, seat 1 took Elspeth, Sun's
Champion's −3 with nothing of power 4 on the board, and the blind judge
called the +1. `judged-fe738e35-926-s1` is that window, with the −3's
purpose as the catalog now declares it (develop and the pin pass it too: an
unknown class matches nothing). `TestPowerSweepWithNothingToHitIsNotUsed`
reproduces the old declaration's pick.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-nopowersweeps`, tables A–E | 1000–1015 | 160 | 77 / 81, 48.7% (41.1–56.5), Elo −9 (−63 to +45), 2 draws | 0 / 2, 77 split |
| `boteval strength --tables wide` against the pin, this change | 1000–1015 | 64 | 35 / 27, 56.5% (44.1–68.1), Elo +45 (−41 to +131), 2 draws | 7 / 4 |
| the same, develop `98c3df32e` | 1000–1015 | 64 | 34 / 28, 54.8% (42.5–66.6), Elo +34 (−52 to +120), 2 draws | 7 / 4 |

The games cannot tell it from noise: Elspeth is in five decks
(esper-control, mono-white-weenie, orzhov-aristocrats, selesnya-tokens and
atraxa-superfriends), and the −3 is a few windows a game. Against
the pin one deal on table E moved, toward the change. It is kept for the
decision it fixes. The suite is 625 of 743 with the new position, the pin
399 (develop 624 of 742, 398).
