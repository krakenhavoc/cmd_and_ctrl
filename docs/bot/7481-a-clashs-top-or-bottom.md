# A clash's top or bottom (#7481, S75)

`Config.PriceClashKeep` (on, `clash_value.go`) answers the bot's own clash
question, "Clash — you revealed X. Where do you put it?" (CR 701.30a), as a
scry of the revealed card, read from the view's reveals as explore's
confirm is: leaving it on top is 0, the bottom is `ScryKeep` less the
card's `drawValue`. Who won is settled by the reveal (CR 701.30d), so only
the next draw is at stake. Before, both answers were unrecognised and the
card always stayed on top: data51 saw Sunken Ruins kept on a ten-land board
with seven cards in hand. `heuristic-clashtop` seats today's heuristic
without it.
