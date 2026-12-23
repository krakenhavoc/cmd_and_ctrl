# A priced row that leaves its creature untapped (#7008, S75)

`Config.PurposedRowsKeepBlocker` (`moves.go`). Found by #3615's precon
sweep: 228 all-heuristic four-seat games on develop `ed1fd14ef`, the six
precon set tables (`PreconStrengthTables`, seeds 50000 + 100·t + g,
g = 0–9) and 24 mixed tables, each one precon beside an aggro, a
combo/aristocrats and a control deck (seeds 51000 + 100·i + g, g = 0–6),
lockstep, rotation, `BlockGrace` off, turn budget 60. A row of the bot's
creature that declares a priced purpose and does not tap it still paid
the flat `tappedBlocker`. Ant Queen's token row priced 0.50 − 0.30 = 0.20,
under the 0.25 pass bar, and was offered 88 times in 5 seat-games without
a use. In the bot's own main phase such a row now pays no blocker. A row
with no priced purpose keeps the charge (ADR 0126 owner decision 6), and
so does every row outside a sorcery-speed window: without it Lion Sash's
graveyard exile crossed `InstantThreshold` by 0.02 in
`judged-bd532d32-1262-s0`, whose judged answer is a pass.

Rerun of the same 228 deals with the change: Ant Queen is used in both
blc-animated-army seat-games it was offered in, and Izoni's sacrifice
row in m3c-graveyard-overdrive leaves the never-used list. 9 of 228
games changed winner. The precons won 13 of 168 mixed-table seats
before and 12 after.

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, lockstep, rotation, Wilson 95% intervals:

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-rowblocker`, precon tables | 61000–61011 | 144 | 72 / 72, 50.0% (41.9–58.1), Elo +0 (−56 to +56), no stalls | 1 / 1, 70 split |
| `boteval strength` against the pin, precon tables, this change | 60000–60007 | 96 | 59 / 36, 62.1% (52.1–71.2), Elo +86 (+14 to +157), 1 stall | 15 / 4, 28 split |
| the same deals, `heuristic-rowblocker` (develop's pricing) against the pin | 60000–60007 | 96 | 60 / 35, 63.2% (53.1–72.2), Elo +94 (+22 to +166), 1 stall | 16 / 4, 27 split |
| strength suite | | 1022 positions on `ed1fd14ef`, 1029 on `96c664185` | 873 and 884, as develop on each (no new miss); the pin 450 and 453 | |

Against the pin, 5 of 96 games played differently and one changed
winner. The change is inside noise in games. It is kept for the clearly
wrong price it removes (`TestAntQueenMakesATokenWithSpareMana`).
