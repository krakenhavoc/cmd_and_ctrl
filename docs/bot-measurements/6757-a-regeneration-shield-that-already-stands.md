# A regeneration shield that already stands (#6757, S75)

On the m3c precon table (#6782), seed 32022, turn 19, Mortivore's
"{B}: Regenerate this creature." was activated 25 times in one
declare-attackers step, Treasures sacrificed to pay for it, until the
engine's loop notice stopped it. `answerSave` stopped a repeat only
while the bot's answer was still on the stack, and a regeneration shield
resolves and leaves it. `Config.ShieldsStand` reads the log instead: the
entry that put each threat on the stack, and the source's resolutions
after the earliest of them; at least one per threat means the shields
stand and no new answer is made. A log that does not show where a threat
came from answers as before. `heuristic-reshield` seats the old rule.
Strength position `reshield-ab02fe75-2294-s3` (area `combat`) passes;
develop and the pin regenerate again. With the change the 32022 replay
ends with a winner at turn 19 instead of stalling (#6761).

Not done here: the "threat" in that game was Omo, Queen of Vesuva's
everything-counter trigger, which harms nothing. Any opponent's item that
targets the creature and declares no damage is still read as removal.

Measured on develop `98c3df32e`, the m3c precon table, both seatings,
lockstep, rotation, Wilson 95%:

| run | seeds | games | result | deal pairs won both ways (this / other) |
|---|---|---:|---|---|
| head to head against `heuristic-nosweepcounts` | 1000–1023 | 48 | 24 / 24, 50.0% (36.4–63.6) | 1 / 1 |
| against the pin | 1000–1011 | 24 | 10 / 14, 41.7% (24.5–61.2) | 1 / 3 |
| develop against the pin, same deals | 1000–1011 | 24 | 10 / 14, 41.7% (24.5–61.2) | — |

The games cannot separate it from noise: the card is one of 99 in one
deck. It is kept because it removes a clearly wrong price with no
regression in the suite (626 of 744, the pin 398) or the games.
