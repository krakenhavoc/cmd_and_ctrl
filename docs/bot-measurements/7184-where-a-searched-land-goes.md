# Where a searched land goes (#7184, S75)

`Config.SearchReadsDest` and `Config.NextTurnHandLand` (see bot.md,
after `Config.SearchNextTurnAnyEntry`) came from two Kodama's Reach
windows. The first is judged23's
`judged-0ffa0b68-1280-s2` (seed 231000, table 10, round 8,
atraxa-superfriends). Kodama's Reach's second basic went to the hand
after the land drop, and a Swamp "unlocked" Liliana, Dreadhorde General
this turn, so it beat the Forest the deck's only colour gap asked for.
`feat/bot-r11-lands8-1`'s `SearchColorsAhead` already scored the Forest
higher; the this-turn bonus outweighed it. The search prompt now carries
`search_dest` and `search_enters_tapped`, and a land headed for the hand
with the land drop spent, or put onto the battlefield tapped by the
search, counts only its next-turn unlock. `search_dest_test.go` pins the
window, a Cultivate-tapped twin and two controls. The frozen view passes
once its prompt carries `search_dest: "hand"`.

The second is judged24's `judged-4e4c3f58-458-s3` (seed 240609, table 6,
round 3, atraxa-superfriends). Kodama's Reach's first basic, put onto the
battlefield tapped, took a Plains. The Plains "unlocked" Atraxa
({G}{W}{U}{B}) next turn (`nextTurnUnlock`), though next turn's land drop,
the Godless Shrine in hand, casts her too. With `NextTurnHandLand` the
next-turn read plays one untapped land from the hand with and without the
searched land, and the Forest wins on colour.
`TestKodamasReachTappedBasicCountsNextTurnsLandDrop` pins it. The frozen
view passes as it is. lands8-2's `TestASearchTakesTheShocklandWhenTappedCostsNothing`
turns the switch off with `SearchNextTurnAnyEntry`, since the Plains in
its hand casts Tyvar next turn either way. Runs: `feat/bot-r11-lands8-2`
plus the change, decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened, lockstep, rotation, turn budget 60.

| run | seeds | games | result |
|---|---|---:|---|
| head to head, `heuristic` vs `heuristic-searchdestblind`, curated and wide | 189000–189011 | 120 | 58 / 60, 49.2% (40.3–58.1), Elo −6; deal pairs 1 / 2 / 56 split, 1 with a draw |
| `heuristic` vs `heuristic-pinned`, curated | 189100–189107 | 48 | 32 / 16, 66.7% (52.5–78.3), Elo +120; deal pairs 10 / 2 / 12 split |
| `heuristic-searchdestblind` vs `heuristic-pinned`, same deals | 189100–189107 | 48 | 32 / 16, the same 48 games (winner and turn) |
| head to head, `heuristic` vs `heuristic-searchnodrop` (both switches on against `NextTurnHandLand` off), curated and wide | 190000–190011 | 120 | 61 / 59, 50.8% (42.0–59.6), Elo +6; deal pairs 1 / 0 / 59 split |
| `heuristic` vs `heuristic-pinned` with both switches, curated | 189100–189107 | 48 | 32 / 16, 66.7% (52.5–78.3), Elo +120; the same 48 winners as without either (47 on the same turn) |

The first three rows were measured before `NextTurnHandLand` was added.
Strength suite with both: 1249 of 1449, the same as lands8-2, pin 528,
no new miss.

The games don't tell either switch apart from noise. Both are kept for
the decisions they fix.
