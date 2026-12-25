# A block that costs nothing is taken (#7235)

judged23 found the bot answering "No blocks" with an untapped creature
home that would live through the block, kill nothing of its own and save
life: Courser of Kruphix (2/4) in front of Orzhov Advokist (3/6),
Harmonic Prodigy (1/3) in front of Y'shtola's 2 commander damage. The pin
blocks in both. What turned them down was `trickRisk` (#6797): a blocker
that lives by one point of toughness, against a player with mana open
and a card in hand, risks `BlockTrickShare` of itself to a pump. That
charge came from a Yawgmoth blocking a prowess Mentor with blue mana
open, where the board says a pump is coming.

With `BlockFreeSurvivors` on, a lone new blocker that lives through the
block, on an attacker nothing else of the bot's blocks, in a block that
loses nothing and saves life or commander damage, is not charged the
trick risk unless the attacker has prowess (`block_free.go`). A blocker
needed elsewhere is still charged that (`neededElsewhere`).
`BaselineConfig()` turns it off; `heuristic-blocktrickanyway` seats
today's heuristic without it.
