# An attack for the monarch or the initiative (#7225, S75)

Combat damage to the monarch makes the attacking player the monarch
(CR 725.2), and combat damage to the player with the initiative takes the
initiative (CR 726.3a). Before #7225 nothing in `aiseat` read
`GameView.monarch` or `GameView.initiative`, so with two seats open to the
same attacker the bot went at whichever its threat order named, and left
the holder a card every end step (seed 310010 turn 4: Stella Lee at
`heuristic2` while the monarch `heuristic0` had nothing untapped).

With `Config.AttackForCrown` (on, `crown_attack.go`), an attack at the
opponent holding the monarch or the initiative is worth
`Config.CrownCards` (2) cards, at `Weights.Hand` each, for each crown it
holds: the draw the holder loses at its next end step and the one the
bot gains at its own. It counts when `attackValueOf` expects the attack to
connect (its reason is "undefended", "outnumbers their blockers" or
"lethal, unblockable") and the attacker has power. Only the first
attacker at the holder this combat earns it, because one hit takes the
crown. An all-in kill is priced as before. `BaselineConfig()` turns it
off; `heuristic-crownblind` seats today's heuristic with it off. The
measurement is in
[the measurement](../bot-measurements/7225-attacks-for-the-monarch-and-the-initiative.md).
