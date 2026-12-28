# A granted miracle is cast in its window (#7970, S75)

`Config.MiracleWindowCloses` (`miracle_window.go`, one call in
`waitmain_hand.go`'s `closesBeforeMain` and one rewrite after the
`freeBeforeHold` chain in `decide`; off = `heuristic-without:MiracleWindowCloses`).
The entry is [`../bot/7970-a-granted-miracle-is-cast-in-its-window.md`](../bot/7970-a-granted-miracle-is-cast-in-its-window.md).

This is judged64's returned `feat/bot-r11-judged64-1`, carried to develop
`f4e4bc1b9` by bot236. The roll-up returned it because its own
`judged-d9a33676-792-s1` missed after #7982. That position now passes the
gate, but #7982's `SplitHalfCasts` reads Cramped Vents as its {3}{B} door,
and a Room in hand projects no ability rows, so the cast is +0.80 (it was
+4.30 while both halves' cost was read as one ten-drop). It is a known miss
under #8251.

**Suite.** 9 judged positions from judged64 (see
`3615-judged-positions-judged64.md`). On develop `f4e4bc1b9`: 2764 / 2958.
On the branch: 2772 / 2967. 8 of the new 9 pass, `judged-d9a33676-792-s1`
is a known miss (#8251), 0 new misses, and no other position changed.
`TestGrantedMiraclePositions` shows the two granted miracle positions
(`judged-1d141191-769-s3`, `judged-045734f6-864-s1`) pass with the switch
and pass priority without it.

**Head to head** against the switch off, on judged64's T1
(`blc-squirreled-away, dsc-miracle-worker, mkc-deep-clue-sea,
otc-desert-bloom`). Two seats each, both seatings (`on,off,on,off` and
`off,on,off,on`), rotation, lockstep, `--block-grace 0`, turn budget 40,
`GOMAXPROCS=1`, seeds 23601000–23601023, the `work/s82-cards` dump with its
35 `reversible_card` printings flattened.

| | result |
|---|---|
| games won by a switch-on seat | 31 / 48 (64.6%, Wilson 50.4–76.6) |
| seeds won by the same policy in both seatings | on 8, off 1, split 15 |
| the dsc-miracle-worker seat with the switch on | 10 / 24 won (41.7%, 24.5–61.2) |
| the dsc-miracle-worker seat with the switch off | 5 / 24 won (20.8%, 9.2–40.5) |
| granted miracle casts taken, switch on | 51 of 61 offers |
| granted miracle casts taken, switch off | 1 of 54 offers (31 "wait for the main phase", 10 a hold's pass) |
| stalls, draws | 0, 0 |

The switch-on seats' interval clears the 50% null, and it removes a clearly
wrong decision: a cast that can only be made now was given up for one that
never comes. Of the 10 offers still passed with the switch on, 8 are priced
below the window's bar ("nothing worth doing") and 2 wait for the stack.

**Strength.** `boteval strength --seeds 4` (curated) against the pin, on
develop `f4e4bc1b9` and on the branch: identical, 14 / 24 (58.3%,
38.8–75.5), Elo +58, pairs 6 same (current 4) / 6 split.
