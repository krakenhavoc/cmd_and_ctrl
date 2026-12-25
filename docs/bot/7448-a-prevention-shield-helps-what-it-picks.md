# A prevention shield helps what it picks (#7448, S75)

`Config.PreventShieldsHelpPick` (`prevent_shield_pick.go`). An activated
row whose whole text is a prevention shield for its target ("Prevent the
next 1 damage that would be dealt to any target this turn", Elvish Healer;
"Prevent all damage that would be dealt to target creature this turn")
helps what it picks, as a clause declared Beneficial does (#6715). The
catalog declares such a row `Answers: prevent` and leaves its clause
undeclared, so `moves.go` priced the pick as harm, by the target's threat.
With the switch an opponent's permanent, or an opponent, is priced below
nothing by `beneficialPickValue`; the bot's own pick keeps its price. A
shield against what the target deals ("damage that would be dealt by
target creature") and a row that also does something else are left as
they were.

In #3615 judged43 (`judged-17b51a55-1393-s1`) the bot tapped Elvish Healer
in its own upkeep, with an empty stack, to shield heuristic0's Vein Ripper
(+11.37), and then paid the Ripper's ward by sacrificing Hagra
Sharpshooter (`judged-17b51a55-1398-s1`, still a known miss: that window
comes after the shield is on the stack). `BaselineConfig()` turns it off,
and `heuristic-preventshieldharm` seats today's heuristic without it.
