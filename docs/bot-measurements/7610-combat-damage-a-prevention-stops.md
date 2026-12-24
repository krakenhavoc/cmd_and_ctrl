# Combat damage a prevention stops (#7610)

`Config.CombatReadsPrevention` (`damage_limit.go`) reads the view's new
`combat_damage_limit`, so a block or an attack is not credited with killing a
creature whose damage is prevented. In `judged-433741be-995-s3` a 4/4 Beast
blocked Regal Behemoth for a kill (+4.53) that Temple Altisaur stops. That
position's frozen view gained the field on the five Dinosaurs the Altisaur
covers. No other frozen view carries it, so no other position can change.

| measurement | seeds | games | result |
|---|---|---:|---|
| strength suite, before and after | – | – | 2173 to 2174 of 2639, 0 new misses |
| head to head against `heuristic-without:CombatReadsPrevention` on lcc-blood-rites, lcc-explorers-of-the-deep, lcc-ahoy-mateys, lcc-veloci-ramp-tor, both seatings, rotated, lockstep | 1000–1023 | 48 | 24 / 48, 50.0% (36.4–63.6), Elo +0; pairs 0 / 0 / 24 split |
| the switch-on chairs' windows in those games with a limited creature on the battlefield, asked with the switch on and off | 1000–1023 | 48 | 149 windows in 4 games; 2 differ, in one game |

It is the only precon table found with a deck that plays one of these cards
(Temple Altisaur). In both differing windows the old price finished a double
block to kill Thrashing Brontodon, a Dinosaur the Altisaur covers. The situation
is rare and the games can't tell the fix from noise. It is kept because the old
price counted a kill the rules prevent, and because the same static is on about
forty catalog cards (Cho-Manno, Vigor, Iroas, Polukranos).

## The other six positions of #7610

They stay known misses. In four the block does kill: two Birds kill Otepec
Huntmaster (`judged-291bb6eb-843-s2`), Bird and Aetherborn Marauder kill
Y'shtola (`judged-afc65c99-540-s2`), a cloaked 2/2 and Archmage Emeritus kill a
cloaked 3/3 (`judged-1b6bcbaf-1953-s1`), a face-down Exalted Angel and Nelly
Borca kill Bayou Groff (`judged-958b33e5-953-s3`). The labels read the first
blocker alone. In `judged-6095c88c-797-s2` the block saves commander damage
(Veyran would go from 8 to 14 of 21, #6796). In `judged-a18d4ec0-2087-s1` the
combat takes the bot from 18 to 8 with 22 power on the attacker's board, which
is #6791's chump.
