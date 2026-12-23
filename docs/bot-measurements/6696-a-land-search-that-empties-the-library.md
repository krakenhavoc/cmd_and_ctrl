# A land search that empties the library (#6696, S75)

`judged-9685ef5d-1999-s2` (round 9): two cards left in the library, with
Tatyova's landfall draw and Icetill Explorer's landfall mill out.
`LandfallKeepsLibrary` already refused the land drop, and the bot's next
picks were Kodama's Reach (+5.24) and Evolving Wilds (+4.14). Each takes
its lands from the library, and each land sets off the same draw and
mill. `Config.SearchKeepsLibrary` (`landfall_library.go`, `searchDecks`)
refuses a cast or activation that declares `lands` when the cards it
takes (its `lands`, `tutors` and `self_mill_tutor`) plus the landfall
draws and mills for each land reach the cards left. The 17 frozen views
holding Icetill Explorer's landfall row now carry its `landfall_payoff`
`mills: 1`, as a live view sends it (additive). The position still
misses: the bot now casts Courser of Kruphix and taps out over Swan Song,
which its known-misses line says. `TestALandSearchThatDecksTheBotIsNotMade`
pins the rule. Off in `heuristic-searchdecks`.
