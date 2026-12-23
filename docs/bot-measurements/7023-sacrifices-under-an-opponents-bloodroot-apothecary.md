# Sacrifices under an opponent's Bloodroot Apothecary (#7023, S75)

With `PriceSacrificePunishers` each permanent a move sacrifices, and each
Treasure its payment cracks, costs the poison an opponent's
`opponent_sacrifice` row gives (`sacrifice_punisher.go`), and a move that
reaches ten counters is refused. `sacrifice_punisher_test.go` pins 54000 B
turn 28: at 34 life and 8 poison the Blood token's draw is a pass
(`heuristic-nosacpunishers` cracks it), a cast the lands pay is priced as
without the Apothecary, one that needs the Treasure is charged its two
counters, and at 8 poison it is refused.
