# Exhume by the creatures it returns, and no mana for a return already castable (#7579, S75)

What `feat/bot-r11-bot40-2` left of bot40's audit. Two switches (bot.md
[Exhume by the creatures it
returns](../bot.md#exhume-by-the-creatures-it-returns-7579-s75), [No mana to
return a card castable from the
graveyard](../bot.md#no-mana-to-return-a-card-castable-from-the-graveyard-7579-s75)):

- `Config.PriceEachPlayerReanimation`: Exhume declares
  `each_player_reanimates` and is worth each seat's best creature back.
  `TestRegrowthTakesExhumeForTheCreatureItReturns` holds the cards named for
  seed 7750006 turn 8: the return takes Exhume, and Woe Strider with the
  switch off. The opponents' graveyards are empty there, because the issue
  does not list them.
- `Config.ReturnRowSkipsCastable`: Phyrexian Reclamation declares `to_hand`,
  and is not paid for a card castable from the graveyard.
  `TestReclamationIsNotPaidForACardCastableFromTheGraveyard` is the shape of
  seed 7750109 turn 8, and pays with the switch off.

Measured on develop `639a9ca08` plus the change, 2026-12-24 UTC. bot40's
`aud-*` decks are not in the repository and no arena deck plays Exhume, so the
measuring binary alone put cards into two of them: Exhume, Phyrexian
Reclamation and Eternal Witness in golgari-reanimator (for Night's Whisper,
Skullclamp and Beast Whisperer), and Exhume in mkc-revenant-recon (for Curate;
it plays Reclamation already). m3c-graveyard-overdrive and selesnya-tokens
filled the table. Lockstep, rotation, `BlockGrace` off, turn budget 60, both
switches off as the baseline, two chairs each, every deal in both seatings.

| run | seeds | games | result |
|---|---|---:|---|
| head to head, `heuristic-without:PriceEachPlayerReanimation+ReturnRowSkipsCastable` | 7579000–7579047 | 96 | 48 / 96, 50.0% (40.2–59.8), Elo +0; pairs 1 / 1 / 46 split; no stalls |

In 40 of the 48 deals the two seatings ended with the same winning chair on the
same turn. The side without the switches paid Reclamation for a creature
castable from the graveyard twice (Eternal Witness and Meteor Golem in one
game), the side with them never. The games show no difference in strength; they
are not a Muldrotha table, where the second switch would act most.

Strength suite: 2161 of 2635 with the switches on and off, the same positions,
no new miss; the pin 787. No position holds Exhume, and the frozen views of
Phyrexian Reclamation were captured before its row declared `to_hand`.

Not measured: games against the pin. Kept for the decisions it fixes, with no
regression in the head to head or the suite.
