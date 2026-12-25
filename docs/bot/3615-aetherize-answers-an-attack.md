# Aetherize answers an attack (#3615, S75)

Aetherize returns the creatures attacking as it resolves. The catalog
declared it as a partial bounce of every opposing creature, which priced
it as a wipe of the table's boards, so the bot cast it in its own main
phase, where nothing attacks and it does nothing. Its sweep now matches
`attacking_creatures` (`game.SweepAttackingCreatures`, every seat's
attackers, none outside combat), and `sweepMatches` reads that as a
creature with an `attacking_target`. Outside combat it is worth nothing
and the bot holds it; with opponents' creatures attacking it is priced
like any bounce sweep of them. `Config.PriceAttackerSweeps` is the
switch: off, `legacyAttackerSweeps` reads the class as the old
declaration, which is what `heuristic-noattackersweeps` seats in the
arena and `BaselineConfig` keeps. Smart auto-pass reads the class too
(`legal.sweepReaches`).
