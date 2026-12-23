# Held-up mana: a row's cost, a shield's sink, instant-speed spends (#7083, #7084, S75)

`Config.HoldUpChargesRows` (#7083) charges an activation with no stamped
cost its row's mana in holdUp's line, and keeps a held shield's or
counterspell's mana from a cheaper sink outside the bot's own main phase.
`Config.InstantKeepsHeldMana` (#7084) makes an instant-speed cast or
activation, and an opponent's tax on its own turn, wait or decline when it
would leave held instant removal uncastable and is worth less than half
of it. `held_spend_test.go` pins 54001 A's sink (`heuristic-freerowsinks`),
54406 A's Abrade and 55302 A's Smothering Tithe
(`heuristic-instantspendsheld`).
