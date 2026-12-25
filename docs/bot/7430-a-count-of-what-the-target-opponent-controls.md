# A count of what the target opponent controls (#7430, S75)

Carpet of Flowers' trigger adds "X mana of any one color, where X is the
number of Islands target opponent controls". The pick is a player, and no
reader knew its X counts what that player controls, so it kept the
ordinary target price, harm to the opponent the bot fears most: the
trigger went at a seat with no Island while another held one (#3615
judged41, `judged-7ea0c192-313-s0` and `judged-a64e442d-685-s0`). With
`Config.PickCountsTargetsPermanents` (`counted_pick.go`) a "target
opponent" pick whose X is "the number of <subtype>s target opponent
controls" is worth one for each permanent of that subtype the opponent
controls (an Island by any means, a shockland too), with the usual target
price only as a tie-break. Only a one-word subtype is read: Reap's "black
permanents" and Superior Numbers' "in excess of" keep the ordinary
price. `BaselineConfig()` turns it off, and `heuristic-countpickflat`
seats today's heuristic without it.
