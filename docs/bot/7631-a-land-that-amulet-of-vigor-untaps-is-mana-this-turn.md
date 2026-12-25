# A land that Amulet of Vigor untaps is mana this turn (#7631, S75)

With five mana, Amulet of Vigor, Cultivate and Merrow Reejerey, the bot passed,
because Cultivate's land enters tapped (`judged-854d4654-624-s1`). The Amulet's
trigger now declares that it untaps what enters tapped (`untaps_tapped_entries`,
[ADR 0241](../decisions/0241-how-often-a-trigger-fires.md)), and so do four cards whose
lands enter untapped. With `Config.CountUntappedEntries` (`tapped_entries.go`) the
turn plan adds one mana for each land a cast puts onto the battlefield tapped, a
tapland drop reads as one that enters untapped, and a search prefers the land that
casts a card in hand now. It counts low: one mana a land however many Amulets there
are, and coloured only when every basic the bot shows makes that colour, since the
view does not say which land a spell finds. `BaselineConfig()` turns it off;
`heuristic-without:CountUntappedEntries` seats today's heuristic without it.
[Measurement](../bot-measurements/7631-instants-spent-for-nothing.md).
"As this enters, choose Believe or Doubt" was answered with the first word
every time, because the options were bare words (#7952). The prompt now carries
the abilities each word turns on
([ADR 0245](../decisions/0245-what-a-named-option-turns-on.md)), and
`Config.PriceNamedOptions` (`named_option.go`) takes the word whose rows yield
more over the bot's next turns. Believe is a 2/2 for each nontoken creature
expected to die, one death a turn, a token's share of them left out. Doubt is
the best return the board offers now, once each end step. Palace Siege's Khans
is the best creature cards of the graveyard back in hand, and its Dragons the
drain on each opponent. A prompt with a word that has a line the bot can't
price keeps the first word: every other card with named options today.

The same switch answers Doubt's own prompt, "you may return a nonland
permanent you own to your hand; if you do, draw a card". Every answer scored 0
there, so the bot returned nothing. Each answer is now the card drawn, less
the replay: the mana it takes from other spells, the turn the permanent is
gone, and the +1/+1 counters and Auras it loses. A token is lost, and a
permanent the bot can't cast next turn costs its whole worth less the card.
`BaselineConfig()` turns it off; `heuristic-without:PriceNamedOptions` in the
arena. In games it was only measured with #7974's switches, and came up in a
handful ([measurement](../bot-measurements/7974-what-five-held-spells-do.md)).
