# A planeswalker near its ultimate, and no focus bonus for a tax (#6897, S75)

`Config.AttackUltimates` and `Config.UntaxedFocus` (`attack_ultimate.go`).
Found by #3615's round-11 judged study. Lord Windgrace two turns from its
−11 board wipe was left to the race and attrition plans, which price seats
only: vigilant Atraxa went at a player through Propaganda
(`judged-618ddef7-1033-s0`), and Evolution Sage at Windgrace's controller
(`judged-b21546e3-2424-s2`). An attack that puts the ultimate of a
planeswalker within two turns of it back by at least a turn (the ultimate
being a loyalty cost larger than the walker enters with, CR 306.5b) is now
taken before those plans when its walker price plus the walker's worth
again clears the pass bar, and an attack a plan sends at that walker's
controller goes at the walker instead: the same creatures can block either.
Tireless Provisioner paid {2}{2} into Ghostly Prison and Sphere of Safety
because the focus seat was behind them (`judged-b21546e3-1604-s1`); the
focus bonus no longer goes to a taxed attack when the same attacker has an
untaxed seat to hit.

Left on #6897: the three windows that pick a seat by life or threat
(`judged-cad8f2fb-2679-s0`, a seat at 104 over one at 11;
`judged-9e8d50de-1264-s1`, Nelly Borca's draw; `judged-88b1c169-895-s3`,
Ghalta into a 15/10 Adeline that trades).

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, lockstep, rotation, Wilson 95% intervals, no stalls,
develop `1b2cd33d4` plus this change:

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-flatdefenders`, tables A–E | 1000–1007 | 80 | 40 / 40, 50.0% (39.3–60.7), Elo +0 | none: 40 split |
| `boteval strength` against the pin, curated | 1000–1011 | 72 | 51 / 21, 70.8% (59.5–80.1), Elo +154 | 17 / 2, 17 split |
| strength suite | | 1004 positions | 805 (+3; no new miss), the pin 443 | |

An exact mirror head to head. It is kept for the clearly wrong decisions it
removes.
