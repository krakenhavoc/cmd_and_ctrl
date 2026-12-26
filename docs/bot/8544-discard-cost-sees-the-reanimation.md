# A discard cost sees the reanimation in hand (#8544, S75)

Survival of the Fittest's "{G}, Discard a creature card" was offered 209
times in bot194's reanimator games (#8528) and never used, and Putrid
Imp's "Discard a card" 0 of 297. On seed 19400004 the bot held Sheoldred,
Whispering One, Exhume and Survival for four turns. Two things stood in the
way:

- `discardsCost` (#2016) charged the creature's keep value in hand.
  #7242's `discardGains`, which credits a reanimation target, was read
  only on discard prompts and at cleanup, and only for a targeted
  reanimation the server lists in `hand_from_graveyard`. Exhume and Living
  Death earned nothing.
- The enumerator offers one payment for such a cost, the seat's cheapest
  by `Options.OrderCostFuel`, and the fuel order didn't know the card would
  be discarded. Survival was offered the Elvish Mystic, never Sheoldred.

With `Config.DiscardCostSeesGains` (on, `discard_cost_gains.go`), an
activated row's discard cost is credited the larger of `discardGains` for
the cards it names and, for each mass return in hand the bot's mana can
cast, what the binned creature cards add to it. Exhume and Crypt Champion
(`each_player_reanimates`) count the change in `eachReanimatesValue`, so
what the opponents get back weighs against it. Living Death
(`returns_graveyard_creatures`) counts the bot's board growing by them. A
permanent that always exiles the bot's discards takes the credit away. The
enumerator now asks the fuel order with `legal.TargetCandidate.Discard`
set for an activated ability's discard cost, and `CostFuelPrice` takes the
same credit off such a card, so the payment offered is the one the bot then
prices. Every other cost (an exile from hand, a sacrifice) asks without it.
Off (`heuristic-without:DiscardCostSeesGains`, and `BaselineConfig()`) a
discard cost is priced by what the cards are worth in hand. Measured in
[8544-discard-cost-sees-the-reanimation](../bot-measurements/8544-discard-cost-sees-the-reanimation.md).
