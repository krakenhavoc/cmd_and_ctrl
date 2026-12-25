# The library is a clock (#6790, S75)

`Config.PriceLibraryClock` (`library_clock.go`). In #3615's round 11 the
bot decked itself in eight lost games on the wide tables, ahead on life
in most: table E's group-hug seat draws for everyone (Howling Mine,
Rites of Flourishing, Temple Bell, Folio of Fancies), and the bot kept
drawing, dredging and exiling as if its library were full. Lord
Windgrace's +2 was used with no card left (En-9042, judged wrong
blind), Tezzeret's Gambit was cast at 0 cards, and Life from the Loam
dredged a library from 26 to 4 in a turn. Two rules on the bot's own
declared draws (`drawsValue`):

- A draw of more cards than the library holds is refused: the bot loses
  at the next state-based action check (CR 704.5b).
- The clock is the cards the library lost per turn of the bot's own
  over its last three turns (the table's draws, mills and its own
  choices alike; one a turn with no history). Two turns of it are kept:
  a card drawn under that floor is worth nothing, and the floors of a
  dredge, a mill cost and an exile-the-top cost (`DredgeLibraryFloor`,
  10) rise to it.

Tezzeret's Gambit now declares its two draws, and so do Teferi, Time
Raveler's −3 and Vraska, Betrayal's Sting's 0 (one each) and Garruk, Primal
Hunter's −3 (`draws_counted: greatest_power`, #6790). A "you may draw"
prompt the library can't cover is declined (`may_draw.go`). Greater Good's
draw (the sacrificed creature's power) is still undeclared. `BaselineConfig()` turns
the switch off; `heuristic-nolibraryclock` seats today's heuristic
without it. Not yet seen: an opponent's mill. (A trigger's exile per
land drop, Valakut Exploration's, is the land drop's, below.)

An attack trigger's draws are the same clock (#7563,
`Config.AttackDrawsCheckLibrary`, `attack_deck_out.go`). Ambling
Stormshell's "whenever this creature attacks, … draw three cards" declared
nothing, so the race plan sent it from a library of two and the bot lost to
the empty draw before combat damage, at 16 and at 32 life (judged49). The
row now declares `fires: self_attacks` and `draws: 3`, and an attacker whose
own mandatory attack triggers draw more cards than the library holds is not
declared: the bot picks again without it, or stops attacking. A "you may"
row is left alone. `BaselineConfig()` turns it off;
`heuristic-without:AttackDrawsCheckLibrary` seats today's heuristic without
it. Other attack triggers that draw and declare nothing are not read yet.

A land drop is priced the same way (#6696,
`Config.LandfallKeepsLibrary`, `landfall_library.go`): when the bot's own
declared landfall draws and mills for one land (`landfall_payoff`'s
`draws` and `mills`, times the triggers per land) reach the cards left in
its library, the drop is priced as a loss. In #3615's round 9
(`judged-9685ef5d-1999-s2`) the bot had two cards left, Tatyova's draw
and Icetill Explorer's mill, and played Reflecting Pool from its
graveyard. Icetill Explorer now declares its mill, and Valakut
Exploration declares its exile of the top card as `mills` 1 (#6790): not
a mill, but a card the library loses per land. Greater Good declares its
draw as `draws_counted: sacrificed_power` (#6790), which the activation
reads off its sacrifice pick (`countSacrificedDraws`), so the clock and
the draw price see the sacrificed creature's power in cards. Off (`BaselineConfig`
and the arena's `heuristic-landfalldecks`) the drop keeps its price.

A land search is priced the same way (#6696, `Config.SearchKeepsLibrary`,
`searchDecks`): a cast or activation that declares `lands` is refused when
the cards it takes from the library (its `lands`, `tutors` and
`self_mill_tutor`) plus the landfall draws and mills for each of its lands
reach the cards left. In the same window Kodama's Reach and Evolving Wilds
were the next picks once the land drop was refused. `lands` is read as
searched from the library, as nearly every row that declares it is; a
"from your hand" row is over-counted by its lands, which only matters a
card or two from empty. Off in `BaselineConfig` and the arena's
`heuristic-searchdecks`.
