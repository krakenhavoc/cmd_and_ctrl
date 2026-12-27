# A return with a condition is priced with it (#8543, S75)

`Config.PriceConditionalReturns` (`conditional_returns.go`; the switch is in
`config_graveyard.go`; off = `heuristic-without:PriceConditionalReturns`). On in
`DefaultConfig`, off in `BaselineConfig`. Wire: `return_terms` beside
`reanimates` on Victimize, Footsteps of the Goryo, Sheoldred's Restoration, Dose
of Dawnglow and Proclamation of Rebirth. Proclamation also declares
`empty_when: "without_targets"`, read by `RefuseUntargetedEmptyCast` (#8414).

| run | result |
|---|---|
| `boteval strength --no-games`, develop `3c55b1051` | 2756 / 2952, 196 known misses |
| the same, branch | 2756 / 2952, 196 known misses, 0 new misses |

No games were played. No built-in or curated deck holds any of the cards, so
every game would be the same game with the switch on and off, and no suite
position holds one whose answer moved. The evidence is the tests alone; how
often the bot casts these cards in real games is not measured.

Tests: `aiseat` `victimize_bot_test.go` plays the real cards through the engine
(Victimize gives up a token for two 6/6s, and is held with no creature or with
only a 30/30; Proclamation is held with nothing it can return; Dose of
Dawnglow's counters go where they kill nothing). `aiseat/heuristic`
`conditional_returns_test.go` covers each reader, with the switch off and with
the terms not met. `cards/effects/tests/r` `reanimation_purpose_8543_test.go`
holds the declarations and what the registry refuses.
