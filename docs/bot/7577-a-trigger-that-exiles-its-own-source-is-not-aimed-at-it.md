# A trigger that exiles its own source is not aimed at it (#7577, S75)

`Config.SelfExilePickSkipsSource` (`self_exile_pick.go`). Greenwarden of
Murasa's dies trigger reads "you may exile it. If you do, return target
card from your graveyard to your hand". The Greenwarden is in the graveyard
when the trigger goes on the stack, so it is a legal pick, and as the
dearest card there it was the one the bot took. The exile then moves the
target out of the graveyard, so nothing came back (bot40: 4 of 11 dies
triggers, seed 7750011 turn 10 over Mulldrifter and Necrotic Ooze). The
row declares no purpose, so the shape is read from the trigger's label in
its shared target key: an "exile it" or "exile this" followed by a return.
For such a trigger of the bot's own, with its source in the bot's
graveyard, the source as a pick is worth nothing and the rest of the pick
keeps its price. `BaselineConfig()` turns it off;
`heuristic-without:SelfExilePickSkipsSource` seats today's heuristic
without it.
