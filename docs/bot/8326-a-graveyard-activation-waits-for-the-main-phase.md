# A graveyard card's activation waits for the main phase (#8326, S75)

The owner's gate on #2457 (ADR 0126's amendment of 2026-10-12,
`waitmain.go`) holds a move that costs mana in the bot's own upkeep and
draw step: a land tapped there stays tapped through both main phases, and
the same move is on offer in the main phase beside every sorcery-speed use
of that mana. #6700 extended it to activations off the battlefield
(`activationWaitsForMain`) and to plays from hand (`handPlayWaitsForMain`:
cycling, channel, a cast given flash). A card in the bot's own graveyard
was neither, so its instant-speed row was an ordinary take there.

On seed 9898102 (data98, `lcc-ahoy-mateys`, round 13) the bot, at 3 life
in its upkeep, paid Skeleton Crew's {5}{B} "return this card from your
graveyard to the battlefield tapped" (+5.26). The gate had set aside
Commit at the untapped 16/16 Genesis Hydra (+27.44), and the activation
left 2 of the bot's 8 mana, so Commit was dead until it untapped. The
Hydra killed the bot in the next turn with Commit in hand. It had made
the same trade in round 10.

With `Config.WaitForMainFromGraveyard` (on, `waitmain_graveyard.go`), an
activation of a card in the bot's own graveyard that costs mana and isn't
sorcery speed waits for the main phase, as one off the battlefield does.
A row whose label says it is only for the bot's upkeep is not held, nor,
in the upkeep, one aimed at a permanent that punishes the bot's draw
(`answersDrawPunisher`). Off (`heuristic-without:WaitForMainFromGraveyard`,
and `BaselineConfig()`) such a row is taken in the upkeep, as before.
Measured in
[8326-a-graveyard-activation-waits-for-the-main-phase](../bot-measurements/8326-a-graveyard-activation-waits-for-the-main-phase.md).
