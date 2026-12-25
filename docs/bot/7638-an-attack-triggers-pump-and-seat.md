# An attack trigger's pump and seat (#7638, S75)

The price of an attack read every creature as it stood; only the kill checks
counted the bot's own attack-trigger pumps. With `Config.AttackPricesOwnPumps`
(`attack_own_pump.go`) the one-attacker price and the wide swing read the
attackers as a declared `self_attacks` team pump leaves them, and damage it
adds to an attacker already declared counts when nothing there can block it. A
race or attrition plan still counts no pump, but once its swing is declared, a
pumping attacker it left home joins when that is worth sending, no block kills
it, and the bot's life covers the crack-back. A pump that lasts (Edgar Markov's
counters) is worth no more than one that doesn't: the row doesn't say.

With `Config.SweepPicksSeat` (`attack_sweep_seat.go`) a member of a wide swing
under way leaves it for a seat where its own trigger kills something, when that
one attack beats the whole swing. `BaselineConfig()` turns both off;
`heuristic-without:AttackPricesOwnPumps+SweepPicksSeat` seats today's heuristic
without them.
