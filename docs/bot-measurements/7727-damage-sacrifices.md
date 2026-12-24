# Damage that an attacker turns into sacrifices is priced as sacrifices (#7727, S75)

**Change.** `Config.BlockReadsDamageSacrifices` (`damage_sacrifices.go`).
Dralnu, Lich Lord ("if damage would be dealt to Dralnu, sacrifice that many
permanents instead") declared no purpose, so the block read it as a 3/3 that
Deathbloom Ritualist's block already killed, and adding Frenzied Devils was a
pure loss (-4.33). Dralnu now declares `damage_sacrifices_permanents`
(additive, `docs/protocol.md`). A block kills nothing of such an attacker
(`blockKillValue` is zero), and the damage its blockers would deal it is worth
its controller's cheapest permanents, one a point, credited in
`blockLossValue`. Off: `heuristic-without:BlockReadsDamageSacrifices` and
`BaselineConfig`.

**Window.** `judged-fe0de35c-1867-s3`'s frozen view predates the declaration,
so as captured it stays a known miss; with Dralnu stamped as the server sends
it now the Devils join the block (+3.54: six sacrifices of nine permanents,
not three), and with the switch off the bot is done blocking
(`TestDralnuBlock7727WithItsViewStamped`, `TestDralnuBlockIsWorthItsSacrifices`).
The guard: the bot's own creature with the same static does not chump a 5/5 at
30 (`TestOwnDralnuDoesNotBlockForFree`).

Runs as in [7725-halving-kill.md](7725-halving-kill.md) (one branch).

| run | seeds | games | result |
|---|---|---:|---|
| `boteval strength --tables precon --seeds 4 --baseline heuristic-without:BlockReadsDamageSacrifices` (head to head, both seatings) | 7945000–7945003 | 48 | 23 / 46 decided, 50.0% (36.1–63.9), Elo +0; pairs 0 / 0, 23 split, 1 with a draw |
| against the pin, develop and the branch | 7900000–7900003 | 48 | see [7725-halving-kill.md](7725-halving-kill.md) |

**Strength suite:** 2265 / 2692 on develop and the branch, no new miss.

**Kept** because it removes a clearly wrong decision with no regression in
games or the suite; Dralnu is in none of these decks, so no game changed.
