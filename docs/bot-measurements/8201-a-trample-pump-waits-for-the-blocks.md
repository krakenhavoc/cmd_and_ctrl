# A trample pump waits for the blocks (#8201)

`Config.HoldTramplePumps` (`trample_pump_hold.go`; off =
`heuristic-without:HoldTramplePumps`). An instant pump of the bot's own
creature that grants trample, and no haste, flying, menace, protection or
"can't be blocked", is held for the blocks as #7698 holds Giant Growth, and
after blocks an attacking pick is priced by `pumpAfterBlocks`.

Measured on develop `7a1829317` (roll-up 88), then rebased onto `da5d9c458`.
The audit decks are local mono-green-stompy, boros-voltron and
mono-white-weenie lists with 10 to 12 pump and protection instants swapped
in (`audit-green-tricks`, `audit-boros-tricks`, `audit-white-tricks`, not
committed); the tables are listed on #8201.

| run | result |
|---|---|
| replay of bot119's 32 audit deals (lockstep, rotation, `--block-grace 0`, turn budget 40, `GOMAXPROCS=1`), branch vs develop | 11 of 32 games diverge; the first changed pick is the hold in each: every #8201 window (11900406 r6, 11900205 r10, 11900407 r6, 11900402 r6, 11900103 r7, 11900102 r6) plus 11900202 r7, 11900200 r10, 11900401 r8 and 11900305 r6, where the held Gaea's Gift is cast after blocks for the same kill. 21 games identical |
| head to head, two `heuristic` vs two `heuristic-without:HoldTramplePumps`, the four audit tables, seeds 11910000–007, both seatings | 33 / 64, 51.6% (Wilson 39.6–63.4), Elo +11; pairs 2 on / 1 off / 29 split |
| `boteval strength --seeds 4` (curated) against the pin `7f9090ce8b6f`, branch vs develop | the same: 16 / 24, 66.7% (46.7–82.0), Elo +120, pairs 5 / 1 / 6 split, 0 stalls |
| strength suite | 2630 / 2848 on both, 0 new misses |

Kept: it removes a clearly wrong decision (a trick shown before blocks, its
hexproof and indestructible spent for nothing) with no regression. The games
can't show the value of keeping Overprotect for a removal spell later: the
head to head is within noise.
