# A draw only Treasures pay for waits for the end step too (#9922, S75)

#6593's hold (`eot_draws.go`) casts a lone draw instant in the end step before the bot's
turn instead of its own main phase. It tested the payment with `manaAvailable`, which
counts no one-shot mana, so a draw that only Treasures could pay looked unpayable and was
cast at once. In seed 28510103, round 12, mono-blue artifacts tapped ten Islands for five
Treasures and then cast Fact or Fiction with four of them, stranding Aetherize through
the opponents' turns.

With `Config.EndStepDrawOneShotMana` the hold pays the draw with the bot's Treasures (and
any other permanent that is sacrificed for mana and costs nothing else, `oneShotUnits`)
when its lands and rocks can't. The Treasures are still there in the end step. It is
cast now, as before, when two or more mana would be left for what it finds, or when it
may find the land drop.

`heuristic-without:EndStepDrawOneShotMana` turns it off; `BaselineConfig` leaves it off.
[Measurement](../bot-measurements/9922-a-draw-only-treasures-pay-for-waits-too.md).
