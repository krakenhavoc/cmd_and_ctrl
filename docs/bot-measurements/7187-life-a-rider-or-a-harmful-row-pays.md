# Life a rider or a Harmful row pays (#7187, S75)

Data24 (#3615) replayed the games roll-ups 23 and 24 and #7131 flipped
toward the pin. In precon DSC 54404 B, dsc-jump-scare's Staff of
Compleation paid 3 life on turns 3 and 4 to proliferate with no counter
on the table (+1.19), because #7117 had charged the declared draw its life
(+2.12 to +0.72) while the two rows that declare nothing priced kept the
LifePayoff proxy. "Pay 1 life: Destroy target permanent you own" at its
own Forest was +1.13.

The catalog declares the proliferate row's `proliferate: 1` rider (#7041)
and the destroy row's clause `Harmful`. `Config.RiderRowsPayLife`
(`declared_life.go`, `heuristic-riderlifeproxy` without it) charges a
rider-only row the life it pays and prices it at the rider alone, without
`ActivateBase`, and charges a row that picks through a Harmful clause too.
On that window the proliferate is −0.36, the destroy −0.17 and the draw
+0.72. Tests: `TestProliferateWithNoCounterIsNotPaidFor`,
`TestProliferateIsPaidForWithCountersToGrow`,
`TestDestroyingItsOwnLandIsNotPaidFor`.

Measured 2026-12-22 UTC on the precon tables that hold the Staff (DSC, M3C,
MKC), lockstep, rotation, both seatings of every deal, `BlockGrace` off,
turn budget 60:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head against `heuristic-riderlifeproxy` | 160000–160015 | 96 | 49 / 47, 51.0% (41.2–60.8), Elo +7 | 1 / 0, 47 split |
| against the pin, with the change | 161000–161007 | 48 | 29 / 19, 60.4% (46.3–73.0), Elo +73 | 7 / 2, 15 split |
| against the pin, `feat/bot-r11-design3-1` (the base), same deals | 161000–161007 | 48 | 28 / 20, 58.3% (44.3–71.2), Elo +58; 47 of 48 the same winner | 6 / 2, 16 split |
| strength suite | | 1,233 positions | 1,080 on both (pin 489), no new misses | |

The head to head is noise: one card in three decks. It is kept because it
removes a clearly wrong decision with no regression. The m3c-tricky-terrain
seat still proliferates a board of counters (+3.69 to +15.59, 54508 B).
