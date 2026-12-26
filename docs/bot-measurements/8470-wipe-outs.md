# Outs to a wipe (#8470, S75)

`Config.WipeReserveCountsOuts` (`wipe_outs.go`; off =
`heuristic-without:WipeReserveCountsOuts`) is [ADR 0247 amendment 1](../decisions/0247-draw-aware-evaluation.md#amendment-1-2026-12-26-8470-outs-to-a-wipe).
It is on in `DefaultConfig` and off in `BaselineConfig`. The field is in
`config_lands.go`, after `DrawsReadOwnLibrary`, and it needs that switch.

**What changes.** `aiseat.DeckCard` gains `Wipe`, read once from the catalog
purpose of the seat's own cards. The own-library model counts the wipes left
in the library. #6658's `KeepWipeReserve`, the price a cast sweep pays for the
wipe it no longer keeps, is scaled by the chance that the next two draws hold
no wipe. With three wipes left in 70 cards the reserve keeps 92% of its value;
with six, 83%; with none, all of it.

Nothing about another seat is read. The fairness tests are in
`aiseat/own_deck_test.go` (`TestOwnDeckOfMarksTheSeatsWipes`) and
`heuristic/wipe_outs_internal_test.go`
(`TestWipeOutsReadNothingOfAnotherSeat`: an opponent's wipes in its library,
hand, graveyard, exile and on the battlefield leave the outs as they were).

**In a window.** On #6658's judged window `judged-d33b07ff-591-s1` (a turn-3
Day of Judgment on a 1/1 and a 3/2 at 40 life, against full hands), the bot
is told a decklist (`wipe_outs_window_internal_test.go`):

| wipes left in the library | share of the reserve kept | decision |
|---:|---:|---|
| 2 (esper-control after this one) | about 0.96 | Pass priority, as with the switch off |
| 12 | under 0.8 | Cast Day of Judgment |
| 12, switch off | 1 | Pass priority |

**Head to head.** `boteval strength --current heuristic --baseline
heuristic-without:WipeReserveCountsOuts --no-suite`, on develop `4a4ba2659`
(roll-up 113) plus this change: lockstep, rotation, turn budget 60, each
deal in both seatings, using the flattened `work/s82-cards` dump (35
`reversible_card` printings).

| tables | games | switch on wins | share (95% CI) | Elo | pairs: same policy won both / split / with a draw | stalls |
|---|---:|---:|---|---|---|---:|
| curated, seeds 1000–1095 | 576 | 288 | 50.0% (45.9–54.1) | +0 (−28 to +28) | 0 / 288 / 0 | 0 |
| precon, seeds 1000–1047 | 576 | 288 | 50.0% (45.9–54.1) | +0 (−28 to +28) | 0 / 288 / 0 | 0 |

Every pair split, every table came out even, and every deck won the same
number of games for each side, so not one game's result changed. Mean turns
of a win were the same on both sides (10.8 curated, 12.5 precon). The
curated decks hold few wipes: esper-control has three (Wrath of God,
Damnation, Day of Judgment), mono-black-aristocrats two, mono-white-weenie
and izzet-spellslinger one each, and the other eight none (Aetherize, a
sweep of attacking creatures, is not a wipe here). At those counts the
reserve moves by 4–8%, and that seldom tips a cast.

**Against the pin.** `boteval strength --seeds 4` (24 games and the suite)
against `heuristic-pinned` at `7f9090ce8b6f`. Develop `4a4ba2659` and this
branch produced the same report line for line: 14 of 24 (58.3%,
38.8–75.5%), Elo +58 (−79 to +196), pairs 6 (4/2) and 6 split, 0 stalls.
The suite scored 2714 / 2912 on both, with 0 new misses (the pin 894). The
suite's positions are views with no decklist told, so the switch has
nothing to read there.

**Kept** because it doesn't regress anything and fixes a price that was
wrong in a way you can see: a deck's last wipe and one of five were charged
the same. The arena tables can't show its value, since none of them holds a
deck with many wipes. The window above shows the decision moving the way the
change intends.
