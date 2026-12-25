# Free damage at an open seat is not passed (#6795, S75)

`decideAttack` sends its best attacker only above `PassThreshold`
(0.25). That bar guards an attack's risks: a block that kills it, a
trade the bot did not want. An attack at a seat with no untapped
creature that can block it has none of those, and what it does cost
is already in its price: the threat scale, and what the attacker is
worth at home until the bot untaps (`keepValue`, #6608). Early in a
game a small creature's attack at an open seat priced under the bar,
Memnite +0.08 and Danitha, Sword of Hope +0.02 (threat ×0.50, needed at
home −0.28), and the bot passed with "nothing worth doing". A blind
judge sent the creature in 8 of the heuristic's 19 misses in 111 judged
attack windows (#3615 round 11).

With `Config.AttackOpenFree` (on, `attack_open_free.go`), when no
attack clears the bar and no wider swing is on, the best attack at a
seat where nothing can block its attacker (`canBeBlockedAt`) is still
sent if its whole price is above zero. An attacker with a `{T}` mana or
activated ability is left out: the attack price does not see what
tapping it gives up. A seat that cannot lose life or take damage is not
open. `BaselineConfig()` turns it off; `heuristic-noopenfree` seats
today's heuristic with it off. The measurement is in
[the measurement](../bot-measurements/6795-free-damage-at-an-open-seat.md).
