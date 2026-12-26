# A counted size is kept at its count in a discard (#8378, S75)

`Config.DiscardKeepsCountedBodies` (`discard_board.go`'s
`keptPermanentValue`, which now reads `cast_size.go`'s `countedBody`; off =
`heuristic-without:DiscardKeepsCountedBodies`). On in `DefaultConfig`, off in
`BaselineConfig`. The field is in `config_hand.go`, after
`DiscardKeepsScarceColor`. Ulvenwald Hydra and Mirkwood Pathmaker now declare
`SizeCounts: land`, as Lumra does. No new seam and no ADR.

**What changes.** Off the battlefield the view shows a characteristic-defining
size as 0/0. #7653 has the cast price read the size the card would have on
entering (`countedBody`). The keep price behind a discard (forced, loot and
cleanup) did not read it. In bot146's game `dd1b17b7` (develop `f517d34bb`,
seed 1465007, table `m3c-graveyard-overdrive, mkc-revenant-recon,
mardu-vampires, blc-squirreled-away`), turn 9, Necrogoyf's upkeep discard was
between Thrill of Possibility (kept at 2.00) and Ulvenwald Hydra (1.50) at ten
lands. The bot threw away the 10/10. With the switch on and the declaration,
the Hydra is kept at 11.65, and the same deal's replay discards Thrill
(`judged-d78efe06-1622-s3`). That game then ends on turn 12, not 15.

| run | games | branch wins | share (95% CI) | pairs same / split | suite |
|---|---:|---:|---|---|---|
| head to head vs `heuristic-without:DiscardKeepsCountedBodies`, two seats each, both seatings, `boteval strength --tables "m3c-graveyard-overdrive,mkc-revenant-recon,mardu-vampires,blc-squirreled-away;m3c-graveyard-overdrive,dimir-ninjas,golgari-reanimator,jund-landfall" --seeds 12 --seed 1466000 --turn-budget 40` | 48 | 24 | 50.0% (36.4–63.6%), Elo +0 | 0 / 24 | — |
| `boteval strength --tables precon --seeds 4` vs the pin `7f9090ce8b6f`, branch | 48 | 33 | 68.8% (54.7–80.1%), Elo +137 | 11 (10 / 1) / 13 | 2689 / 2894 |
| the same, develop `f517d34bb` | 48 | 32 | 66.7% (52.5–78.3%), Elo +120 | 12 (10 / 2) / 12 | 2688 / 2894 |

Two of the 48 precon strength games changed. Table 4, seed 1002, unswapped: a
pin win on turn 11 became a current win on turn 10. Table 5, seed 1001,
unswapped: still a current win, one turn later. The suite's one extra pass is
the new position.

**What the head to head shows.** The switch is in the head to head's
"baseline" too, with the declaration, so both sides now cast the Hydra at its
size. Only the discard differs, and it changed no deal's outcome in 48 games.
The change is kept because it removes a clearly wrong pick (the deck's biggest
creature discarded as a 0/0) and is noise in games.

**What is left.** Allosaurus Rider (1 plus its lands) and Lumbering Worldwagon
(power only) count lands but are not exactly `SizeCountsLands`, so they still
read 0/0 off the battlefield.
