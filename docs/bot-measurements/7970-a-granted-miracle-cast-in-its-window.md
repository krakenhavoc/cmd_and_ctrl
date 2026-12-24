# A granted miracle is cast in its window (#7970, S75)

`Config.MiracleWindowCloses` (`miracle_window.go`, one call in
`waitmain_hand.go`'s `closesBeforeMain` and one rewrite after
`freeBeforeHold` in `Decide`; off = `heuristic-without:MiracleWindowCloses`).

**The miss.** A miracle cast is offered while its trigger resolves, and the
bot's pass ends it (CR 702.94a). #6700 let a printed miracle (`miracle`)
through the wait-for-the-main-phase gate, but Aminatou, Veil Piercer's
granted miracle is keyed `granted-miracle`, so the gate held it. A hold's
pass (`hold for an opponent's turn: …`) dropped one too. In #3615
judged64's 24 games the dsc-miracle-worker seat was offered 15 granted
miracle casts and took none; the 3 printed miracle offers were all taken.

| reason the bot passed | offers |
|---|---:|
| wait for the main phase | 11 |
| hold for an opponent's turn (Stroke of Midnight, Path to Exile, Anguished Unmaking held) | 3 |
| priced below passing (Grasp of Fate, +0.90) | 1 |

**Suite.** 9 new judged positions (see
`3615-judged-positions-judged64.md`), three of them this miss. On develop
`cf9e545bf`: 2493 / 2755. On the branch: 2502 / 2764. The 9 new ones
pass, develop misses the three miracle ones, and no other position changed.

**Head to head** against the switch off, on judged64's T1
(`blc-squirreled-away, dsc-miracle-worker, mkc-deep-clue-sea,
otc-desert-bloom`). Two seats each, both seatings (`on,off,on,off` and
`off,on,off,on`), rotation, lockstep, `--block-grace 0`, turn budget 40,
`GOMAXPROCS=1`, seeds 7970000–7970015.

| | result |
|---|---|
| games won by a switch-on seat | 17 / 32 (53.1%, Wilson 36.4–69.1) |
| seeds won by the same policy in both seatings | on 4, off 3, split 9 |
| the dsc-miracle-worker seat with the switch on | 7 / 16 won (43.8%, 23.1–66.8) |
| the dsc-miracle-worker seat with the switch off | 4 / 16 won (25.0%, 10.2–49.5) |
| stalls, draws | 0, 0 |

The result is within noise. The switch removes a clearly wrong decision:
a cast that can only be made now is given up for one that never comes.

**Strength.** `boteval strength --seeds 4` (curated, the `work/s82-cards` dump with its 35 `reversible_card` printings flattened) against the pin, on develop `cf9e545bf` and on the branch: identical, 16 / 24 (66.7%, 46.7–82.0), Elo +120, pairs 6 same (current 5) / 6 split.
