# A cast engine goes down before its fuel (#6696, S75)

`Config.PriceCastEngines` (`cast_engines.go`) reads the same `you_cast`
rows on permanents: Vedalken Archmage's card for each artifact spell,
Sai's Thopter, Beast Whisperer, the Enchantresses, Young Pyromancer. A
cast is worth one firing of each such row already on the bot's
battlefield that it sets off; an instant or a card with flash is not,
since it sets the row off whenever it is cast. In the turn plan a set
holding an engine and spells it fires on counts one firing for each of
them cast after it, and the engine goes first when the mana allows it.
Spells left for later turns count nothing: pricing the whole hand put
Monastery Mentor down over better plays in the strength suite. Off in
`heuristic-without:PriceCastEngines`;
[the measurement](../bot-measurements/6696-search-and-cast-engines.md).

**A lock on the bot's life gain** (#7708, `LifeGainReadsLock`,
`life_gain_lock.go`): while the bot's seat can't gain life
(`PlayerView.CantGainLife`: The Lord of Pain, Erebos, Skullcrack), a
`Fires life_gain` row fires never, and a level whose every addition fires
on life gain is priced at half `ActivateBase`: under The Lord of Pain,
Gourmand's Talent's level 2 falls below a Clue's draw. Measurement:
[7708](../bot-measurements/7708-life-gain-lock.md).
