# Held removal and the attack it opens (#6719, S75)

Two of #6719's blind-confirmed windows from [the lost
games](3615-learning-from-lost-games.md) are fixed (bot.md
[Held removal and the attack it opens](../bot.md#held-removal-and-the-attack-it-opens-6719-s75)):
B 5015 sw and C 5000 sw, Cyclonic Rift at sorcery speed, released by an
attack worth two damage. `judged-3ddf5815-1531-s3` (Beast Within held)
passes with them. The third, A 5016 sw (Reclamation Sage's destroy at
Purphoros), was fixed by #6774. `removal_threat_test.go` pins the rule,
with the logged pick under the switch off. The arena pin
(`opening_roll_pin_test.go`) is re-pinned by hand: in seeds 31 and 107 a
Lightning Bolt at a 2/2 Commander Bear that only opened a two-damage
swing is now held. Since #6767 one more #6719 window passes:
`judged-b172030a-1356-s1` (Path to Exile kept for the Avenger), and since
round 11's wide-table positions (#6807) `judged-2f33cc4d-785-s2` (Path
held at instant speed rather than fired at Beast Whisperer).

Measured on develop `92e2f6c21` plus the change, 2026-12-17 UTC, curated
tables, decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened, lockstep, rotation, Wilson 95%
intervals, no stalls:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head against `heuristic-chipopenings` | 1000–1047 | 288 | 142 / 146, 49.3% (43.6–55.1), Elo −5 (−45 to +35) | 19 current, 21 baseline, 104 split |
| against the pin | 1000–1011 | 72 | 45 / 27, 62.5% (51.0–72.8), Elo +89 (+7 to +171) | 11 current, 2 pinned, 23 split |
| develop against the pin, the same deals | 1000–1011 | 72 | 41 / 31, 56.9% (45.4–67.7), Elo +49 (−32 to +129) | 7 current, 2 pinned, 27 split |
| strength suite | | 844 positions | 683 (develop `5c2266282` 679), the pin 416 | |

The head to head is noise. The change is kept for the windows it fixes,
with no new miss in the suite.
