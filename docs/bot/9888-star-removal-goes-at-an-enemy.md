# At a Star table, removal goes at an enemy before an ally (#9888, S75)

ADR 0252 §6 makes the focus of the bot's attacks and removal an enemy whenever one is in
the game. Removal didn't follow: `removalBoost` scaled a pick by `LeaderBoost` only for the
table threat model's leader and by 1 for everyone else, so an ally of convenience's
permanent was priced as an enemy's. In judged125's 20 Star games, 46 of 135 targeted
removal picks went at an ally, among them a turn-2 Wild Slash at the ally's Knight of the
White Orchid over the enemy's Viscera Seer (seed 12500402).

With `Config.StarAllyRemoval` (`star_removal.go`) a removal pick at an ally of
convenience's permanent, and an answer at its spell (`answerBoost`, which counters use),
is scaled by `StarAllyWeight / StarEnemyWeight` (0.25). An ally one departure from winning
(`StarRacingAllyWeight`) is unchanged, and so is every other table.

`heuristic-without:StarAllyRemoval` turns it off; `BaselineConfig` leaves it off.
[Measurement](../bot-measurements/9888-star-removal-goes-at-an-enemy.md).
