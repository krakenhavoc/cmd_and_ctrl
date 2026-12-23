# A mana creature's attack and the casts its mana pays for (#7191, misc7)

`Config.AttackKeepsCastMana` (`attack_cast_mana.go`,
`heuristic-dorksattack` without it). An attack with an untapped mana
creature without vigilance is charged what the bot's hand casts this
turn with the mana it can make now (and a land drop still to come) less
what it casts with that creature tapped. Test:
`TestManaCreatureAttackKeepsTheCastItPays`, judged21's
`judged-a89f0504-652-s2` window rebuilt by hand (Forest, Birds and
Llanowar Elves untapped, Chromatic Lantern in hand, a Bear already
attacking a seat at 42): the Elves stay home, they join the Bear with the
switch off, and they join it with an empty hand.

Measured 2026-12-22 UTC on develop `455ec7d47` plus the change, decks
from the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened, lockstep, `BlockGrace` off, turn budget 60, Wilson 95%
intervals:

| run | deals | games | result | deal pairs |
|---|---|---:|---|---|
| four seats, chairs A,B,A,B then B,A,B,A on each deal, change against `heuristic-dorksattack`, judged21 tables 4 and 18, curated A and B | 4 × 24, seeds 207000–207023 | 192 | 95 / 97, 49.5% (42.5–56.5), Elo −4 | 0 / 1, 95 split |
| `boteval strength --seeds 8 --seed 205000` against the pin | | 48 | 33 / 15, 68.8% (54.7–80.1), Elo +137; develop's binary on the same deals: every game the same winner on the same turn | 11 / 2, 11 split |
| strength suite | | 1,233 | 1085 on both, no new miss; pin 489 | |

The window is rare: 24 logged games on judged21's two tables held 8
attacks by a mana creature, so the games cannot move. The change is kept
for the wrong attack it removes, with no regression.

The issue's other window, `judged-d44b2c23-386-s0` (Elvish Mystic at a
seat with an untapped Thieving Skydiver), is a trade and not a free kill:
the Mystic's 1 damage kills the 2/1 Skydiver, so the existing
`soloExchange` read ("blockers can't profit") is not changed.
The owner agreed on 2026-12-23, so that position's label accepts the
attack as well as staying home.

`judged-a89f0504-652-s2` itself still attacks. Its hand also holds
Rampant Growth, which Forest and Birds pay for without the Elves, so the
attack costs the Lantern's cast but not the turn's mana. With Rampant
Growth taken out of the hand the bot stays home.
The owner agreed on 2026-12-23 that this one is arguable too, so its label
accepts the attack as well as staying home, and it left `known-misses.txt`.
