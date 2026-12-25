# The library floor holds a land drop, a land search and Ugin's +1 (#8237, S75)

`Config.LibraryFloorGatesLands` (`library_floor_lands.go`; one check in
`land_order.go`'s `landDropValue` and two in `moves.go` beside
`searchDecks`; off = `heuristic-without:LibraryFloorGatesLands`). It's on
in `DefaultConfig` and off in `BaselineConfig`. The field is in
`config_cards.go`, beside `PriceLibraryClock`.

**What changes.** Once the library clock (#6790) has read the bot's
library at two of its turns, two things are declined (`millCostDeclined`),
as a mill or a dredge under the floor already is:

- a land drop whose own declared landfall rows take the library under the
  clock's floor (two turns of the clock);
- a land search (a cast or an activation with `Lands`) whose lands, tutors
  and landfall do the same.

A card exiled that the bot may play (Valakut Exploration,
`HorizonKeepsPlayableExile`) is not counted. Before the switch, only a
land that emptied the library was refused (`landfall_library.go`, #6696).

Two catalog rows now declare what they take:

- **Zimone, Mystery Unraveler**'s landfall declares manifest dread's two
  cards (`LandfallPayoff.Mills 2`). The library horizon (#7124) now prices
  them too, as it prices Valakut's exile.
- **Ugin, the Ineffable**'s +1 declares its exiled card (`SelfMills 1`),
  which `MillsKeepLibrary` (#7175) holds to the same floor.

A cast from the top of the library (One with the Multiverse, Bolas's
Citadel) is unchanged. It waits on the owner decision asked on #8237.

**The windows.** The data92 game (seed 9292602) does not replay on develop
`da5d9c458` or on roll-up 90 `4b7e45a1b` with this dump. Zimone's seat
dies to life damage there, at -2. I ran the same table, seeds 9292600–607
(`--planechase --oracle-text`), with a decision log. The gate fired in one
game, 9292605. That's 11 land drops and 46 cast offers (Rampant Growth and
the like), on turns 19–20 at libraries of 14–26, with the clock near ten a
turn. Zimone's seat won that game on both builds (at 22 life on develop and
2 on the branch). The other seven games were identical to develop.

| run | games | branch wins | share (95% CI) | pairs same / split | suite |
|---|---:|---:|---|---|---|
| head to head vs `heuristic-without:LibraryFloorGatesLands`, two seats each, both seatings, `--rotate --lockstep --block-grace 0`, turn budget 40, `GOMAXPROCS=1`, `--planechase --oracle-text`: `dsc-jump-scare, mkc-blame-game, blc-peace-offering, m3c-creative-energy`, seeds 8237100–115 | 32 | 16 | 50.0% (33.6–66.4%) | 0 / 16 | — |
| the same without Planechase, `simic-ramp, group-hug, dsc-jump-scare, m3c-creative-energy`, seeds 8237200–215 | 32 | 17 | 53.1% (36.4–69.1%) | 1 / 15 | — |
| both tables | 64 | 33 | 51.6% (39.6–63.4%) | 1 / 31 | — |
| `boteval strength --seeds 4 --parallel 1` vs the pin `7f9090ce8b6f`, develop `da5d9c458` | 24 | 15 | 62.5% (42.7–78.8%), Elo +89 | — | 2630 / 2848 |
| the same, branch | 24 | 15 | 62.5% (42.7–78.8%), Elo +89 | — | 2630 / 2848 |

In the Planechase head to head, the same chair won both seatings of every
deal, on the same round, so the switch changed no result. On the group-hug
table, 10 seats lost to an empty draw, at 5 to 34 life. Each was the same
deck in both seatings of its deal, once on and once off. The table's
draws, not the bot's land drops, emptied those libraries, and the gate
doesn't reach them. Against the pin, the score and the suite are the same
as develop's, with no new miss. The dump is `work/s82-cards` with its
`reversible_card` printings flattened.

The change is kept because it removes a clearly wrong decision: a land
drop or a land search taken under the floor in a game the library is
losing. It changes nothing else measured.

Tests (`aiseat/heuristic`, `library_floor_lands_test.go`):

- `TestALandUnderTheLibraryFloorIsNotTaken` is seed 9292602's shape:
  library 14, losing eight a turn. The Forest and Kodama's Reach are
  declined with the switch on. With it off, the Reach is taken and the
  land is priced at or over passing. At 40 cards nothing changes.
- `TestALandWithNoLandfallTakeIsPlayedUnderTheFloor` guards a land drop
  that takes no cards.
- `TestUginsExileTheTopKeepsTheLibraryFloor`: the +1 is taken at 10 cards
  with the old row and kept with the declared one. At 40 cards it's taken.

The "switch off" case of `TestALandDropUnderTheHorizonIsALateLand` turns
this switch off as well, since the floor (20 cards there) would also hold
that land.
