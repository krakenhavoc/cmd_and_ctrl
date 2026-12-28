# Filter artifacts are cast for what else they do (#9555, S75)

Any noncreature permanent with a mana ability was priced as a mana source, 1.00, below
the 1.20 of the card it costs. A real rock is cast anyway, for its ramp premium or as an
idle rock, but both ask for mana the bot can make every turn. Prophetic Prism only filters
mana, Mimic makes its mana once, and Dragonbroods' Relic taps a creature, which the
auto-tapper never does. So the bot held them all game, even beside idle lands.

**The rule.** With `Config.FilterRowsPriced` (`filter_rows.go`), the cast of such a card is
priced by its other abilities, as an artifact with no mana ability is (ADR 0126 §3). It
applies when both of these are true:

- its mana abilities give the bot no extra mana each turn;
- it has a triggered or activated ability besides, one that works on the battlefield.

About 44 catalog cards qualify. Springleaf Drum (only mana) and Moonsnare Prototype (its
other ability is used from the hand) do not.

**Only the cast reads it.** On the battlefield the card keeps a mana source's price, so
what sacrificing it costs does not change.

`BaselineConfig()` turns it off. `heuristic-without:FilterRowsPriced` seats today's
heuristic without it.
