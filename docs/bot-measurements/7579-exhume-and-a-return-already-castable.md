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

## With the rest of its batch, and against the pin

Run on `7d8503d75`, develop through #7688 plus the batch of #7546, #7579, #7242
and #7317, 2026-12-24 UTC. "Off" is
`heuristic-without:CrackBackTeamGrowth+PriceEachPlayerReanimation+ReturnRowSkipsCastable+DiscardKeepsAnswers+DiscardSeesReturn+PriceTypedEnterTriggers`.
`boteval strength` on its three curated tables, both seatings, no stalls. None
of these decks plays Exhume.

| run | seeds | games | result |
|---|---|---:|---|
| all six on, against the pin | 1000–1003 | 24 | 17 / 24, 70.8% (50.8–85.1), Elo +154 |
| all six off, against the pin | 1000–1003 | 24 | 19 / 24, 79.2% (59.5–90.8), Elo +232 |
| all six on, against all six off | 1000–1023 | 144 | 71 / 144, 49.3% (41.3–57.4), Elo -5; pairs 3 / 4 / 65 split |

The two pin runs differ in two games, both against the batch, so the head to head
was run to check: it finds no difference. It could not show one smaller than
about eight points.

Kept for the decisions it fixes, with no regression in the head to heads or the
suite.
