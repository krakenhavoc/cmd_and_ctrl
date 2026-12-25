# Held removal keeps its mana (#6770, S75)

Instant removal held for an opponent's turn was no hold card for
`HoldUpMana` (below; #6599 left it out, because beside another removal of
the same creature it was counted twice), so the turn plan spent its mana
and the held answer never fired: Infernal Grasp held for Torbran while the
bot tapped out for Falkenrath Noble, and Torbran doubled Purphoros for two
rounds. With `Config.HoldRemovalMana` (on) held removal is a sure hold card:
the end step before the bot's turn casts it at the latest. Its value is
`holdRemovalShare` (0.5) of its best pick's price, since spending the mana
loses only the chance to cast it before the bot's next turn, not the card.
The set that keeps its mana leaves out every other cast at the same pick.
A damage pick is not held this way (early burn is not worth a turn's
development), and the window's line is moved to the card's best pick
(`held_pick.go`) before the hold weighs it. `BaselineConfig()` turns it
off; `heuristic-noremovalmana` seats today's heuristic without it.
With `Config.HoldRemovalEveryPick` (on, #8045, `hold_removal_picks.go`) a
held cast with several picks (Curtains' Call's two creatures) is a hold card
too, at every pick, where it had none and the plan tapped out around it.
`heuristic-without:HoldRemovalEveryPick` seats today's heuristic without it.
