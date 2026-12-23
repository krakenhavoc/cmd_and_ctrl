# Modal trigger bullets (#4674, S79)

`heuristic-nomodepicks` is today's heuristic with `PriceModePicks` off: every
`mode_pick` answer scores 0 again, so an "up to" prompt is answered with none.
The fixed policy prices each answer by its bullets' purposes and best legal
targets (`mode_bullets`, [bot.md](../bot.md#enumerating-a-modal-announcement-764)).
The cards it changes (Ertai Resurrected, Hullbreaker Horror, Ravager Wurm, The
Ruinous Wrecking Crew) are in no curated deck, so the evidence is the
position tests (`heuristic/mode_pick_test.go`) and the real-engine
regression (`aiseat/mode_pick_bot_test.go`: Ertai destroys an opponent's
creature with the price on and chooses none with it off, spares its own,
and the Crew at X = 2 takes the rummage and the drain).

The arena is the check that nothing else moved. The 2026-11-03 UTC run used
develop `e1b6012f` plus #4674, the four pool2 decks, seeds 2000–2023,
rotation and lockstep, all four seats `heuristic` and then all four
`heuristic-nomodepicks` (24 games each). All 48 ended with a winner and none
stalled. The two runs were identical game for game (same winner and length
in all 24), and each recorded the same two `mode_pick` windows, Charming
Prince's "choose one", answered with its first bullet: its blink clause can
pick the bot's own creature and declares no direction, so it is not priced.
The labelled position suite and the gated heuristic games passed. Reports
are local under `data/arena-4674/` (gitignored).
