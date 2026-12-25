# Which die to ignore (#8112, S75)

`Config.PriceDiceIgnore` (on, `dice_ignore.go`) answers the roller's own
"choose one of those rolls to ignore" (Probability Flux, Ichor Elixir,
Squid Fire Knight's sticker) by ignoring the worst roll: a numbered die's
lowest, and on the planar die anything before a chaos, which is the plane's
own trigger for its controller. A blank and a planeswalk are equal, because
the bot doesn't price planes, so the first answer stands between them. A
question about another player's dice is left alone. Before, every answer
was unrecognised and die 1 was always ignored: data87 saw a chaos under City
of the Daleks thrown away for a blank. `heuristic-without:PriceDiceIgnore`
seats today's heuristic without it.
