# A creature that untaps on others' turns loses no block (#8010, S75)

Endbringer reads "Untap this creature during each other player's untap step".
The view now stamps such a permanent `untaps_on_others_turns`
(`game.OtherUntapStepCheckerLocked`, `stampNoUntap`): a live untap-step
permission untaps it in the untap step of every other live player, as
Endbringer's, Thousand Moons Infantry's and Seedborn Muse's do. With
`Config.TapUntapsOnOthersTurns` (`untap_others.go`), tapping such a creature
on the bot's own turn, or on an opponent's turn once that turn's blockers are
declared, is charged no lost block. That covers `tapCreatureCost` and
`tapKeepExtra`. Its attack is charged no crack-back either (`keepValue`), as
a vigilant attacker's. Before an opponent's blocks it is still that combat's
blocker.

In judged66's seed 6666302, Endbringer was offered 145 pings, 97 "can't
attack or block" and 24 draws, and none was used. Its controller was at 11
life 1v1 against two 5/6 Pyrogoyfs, and each tap was priced about −20 as
"taps blockers it needs at home". `BaselineConfig()` turns it off;
`heuristic-without:TapUntapsOnOthersTurns` seats today's heuristic without
it. [Measurement](../bot-measurements/8010-a-creature-that-untaps-on-others-turns.md).
