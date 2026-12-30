# A draw only Treasures pay for waits for the end step too (#9922, S75)

#6593's hold (`eot_draws.go`) casts a lone draw instant in the end step before the bot's
turn instead of its own main phase. It tested the payment with `manaAvailable`, which
counts no one-shot mana, so a draw that only Treasures could pay looked unpayable and was
cast at once. In seed 28510103, round 12, mono-blue artifacts tapped ten Islands for five
Treasures and then cast Fact or Fiction with four of them, stranding Aetherize through
the opponents' turns.

Under `Config.HoldDrawsForEndStep` the hold now pays the draw with the bot's Treasures
(and any other permanent that is sacrificed for mana and costs nothing else,
`oneShotUnits`) when its lands and rocks can't. The Treasures are still there in the end
step. It is cast now, as before, when two or more mana would be left for what it finds,
or when it may find the land drop, unless #9911's stranded-answer check
(`eot_draw_answers.go`) finds an instant-speed card the open mana pays now and the mana
left after the draw doesn't. That check reads the same units, Treasures included: with six
Treasures, Fact or Fiction leaves two, Aetherize needs four, so the draw waits and
Aetherize stays castable through the opponents' turns.

There is no switch of its own (`config_*` was another lane's held file when it landed);
`heuristic-without:HoldDrawsForEndStep` and `BaselineConfig` turn the whole hold off.
[Measurement](../bot-measurements/9922-a-draw-only-treasures-pay-for-waits-too.md).
