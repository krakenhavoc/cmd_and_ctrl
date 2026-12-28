# A landfall payoff before the land drop, read by the cast it costs (#9041, S75)

`Config.LandfallPayoffKeepsBestCast` (`landfall_keeps_best.go`) and
`Config.LandfallBestCastPricesUnlocked` (`landfall_unlocked.go`) are two guards
on `LandfallPayoffFirst`
([#6765](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6765)), which casts a
landfall payoff before the turn's land drop so that the land triggers it. The two
guards correct its order in opposite directions.

**The payoff went first and cost the turn's best cast.** `LandfallPayoffBySpend`
lets the payoff go first whenever the turn still spends as much mana after it, but
the spend search counts mana value, not the cards it buys. In bot244's seed
24400000, turn 3, Lord Windgrace's seat had five sources, a Mountain in hand,
Lord Windgrace (+7.50) castable from the command zone and Druid Class (+2.21) in
hand. Druid Class plus Deadly Rollick spends six, the same as Windgrace with the
land first. So Druid Class went down for the Mountain's one life, four mana were
left, and the commander stayed home. Now a payoff does not go first when the
best-priced cast on offer is payable with the land first but not after the payoff.

**The land went first when the payoff was cast anyway.** `LandfallPayoffBestCast`
([#7379](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7379)) casts the
best-priced payoff first, but only when the land makes no hand card payable. In
seed 24400002, turn 2, a Forest made Earthbender Ascension payable, so the Forest
went first. The bot then cast Druid Class (+4.45) over Earthbender (+2.23), as it
would have before the land, and the Forest gained nothing. Now each card the land
unlocks is priced as a cast of it (rocknow.go's way of pricing a card not on offer),
and when the payoff outprices all of them, the payoff goes first.

Both windows are strength-suite positions (`judged-b7b86c61-436-s1`,
`judged-4c636458-286-s3`). `BaselineConfig()` turns both switches off, and
`heuristic-without:LandfallBestCastPricesUnlocked+LandfallPayoffKeepsBestCast`
seats today's heuristic without them. The games are in
[9041-landfall-payoff-and-the-land-drop.md](../bot-measurements/9041-landfall-payoff-and-the-land-drop.md).
