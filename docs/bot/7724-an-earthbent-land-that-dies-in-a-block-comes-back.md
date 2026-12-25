# An earthbent land that dies in a block comes back (#7724, S75)

Earthbend makes a land a 0/0 creature with +1/+1 counters, and when it dies or
is exiled it returns to the battlefield tapped. The return was on the wire only
as a delayed trigger's label, so a block charged an earthbent land as a card
lost. In `judged-2b0cd995-1635-s1` the bot at 12 chumped Teysa Karlov with
Delighted Halfling, not with its earthbent Smoldering Marsh, whose return
triggers Bristly Bill and Druid Class. The server now marks the return
(`delayed_triggers[].returns`, `"battlefield_tapped"`, [protocol.md](../protocol.md)),
and both landfall rows declare what they pay (Bill's new
`landfall_payoff.target_counters` 1, Druid Class's `life_gain` 1). With
`Config.BlockEarthbendReturns` (`block_earthbend.go`), a blocker the bot owns that
such a return names is charged its body less what one land entering pays through
the bot's landfall rows, never its worth as a card, and it is not a card traded
(`cardTradeCost`). A landfall row's `target_counters` is priced as counters on
its source are. The window's frozen view predates the fields, so it stays a
known miss; `TestEarthbentBlockerOnItsWindow` stamps them and passes.
`BaselineConfig()` turns it off, `heuristic-without:BlockEarthbendReturns` in the
arena. [Measurement](../bot-measurements/7724-earthbent-blockers.md).
