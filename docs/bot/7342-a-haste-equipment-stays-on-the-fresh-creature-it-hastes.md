# A haste Equipment stays on the fresh creature it hastes (#7342, S75)

`Config.EquipKeepsFreshHaste` (`equip_move.go`'s `hostNeedsHaste`). Before
the bot's attack (its precombat main phase or beginning of combat), an
equip that moves a haste Equipment (Lightning Greaves, Swiftfoot Boots)
off a creature that entered this turn onto one that did not is an idle
equip, priced below passing like the other idle equips of #2449. The host
needs the haste to attack; the new host could attack already. A move
between two creatures that both entered this turn is left to #2449's
value comparison, as `equip_haste.go` leaves it.

Without it two rules disagreed. In #3615 judged33
(`judged-cfe6fd3e-2720-s3`) Boots went from Archmage Emeritus, cast that
turn, to Liberator, Urza's Battlethopter (the bigger creature, so #2449's
comparison let it through), then back to the now summoning-sick Emeritus
by #7150's haste rule: five equips at {1}, spending the mana Dovin's Veto
needed. `BaselineConfig()` turns it off, and `heuristic-equipleavesfresh`
seats today's heuristic without it.
