# Held removal keeps its mana (#6770, S75)

`Config.HoldRemovalMana` (bot.md [Held removal keeps its
mana](../bot.md#held-removal-keeps-its-mana-6770-s75)) makes held instant
removal a hold card for `HoldUpMana`. `removal_mana_test.go` pins round
11's A 11034 sw window: on four Swamps with Infernal Grasp held for
Torbran, the bot passes rather than tapping out for Falkenrath Noble (with
the switch off it casts the Noble), and still casts a two-drop that leaves
the Grasp's mana.

A first version held the removal at its whole price and let a held burn
spell count. It missed three suite positions it had passed: Utter End
left in hand at a lethal Kalonian Hydra (the hold weighed the decision's
line before `held_pick.go` moved it to the best pick), ramp skipped for a
held Bolt, and Y'shtola not deployed. The kept version holds at half the
price, leaves damage out, and moves the line first.

Measured on develop `fc6fbe719` plus the change, 2026-12-18 UTC, the
curated tables, decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened, lockstep, rotation, turn budget 60,
Wilson 95% intervals, no stalls:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head against `heuristic-noremovalthreat` | 1000–1023 | 144 | 77 / 67, 53.5% (45.3–61.4), Elo +24 (−32 to +81) | 5 current, 0 baseline, 67 split |
| strength suite | | 896 positions | 729, as develop (no new miss) | |

The head to head leans toward the change without leaving noise. Neither
#6660 known miss passes: Council's Judgment declares no purpose, and the
Adeline window had dealt the bot no commander damage (#6660's diagnosis).
