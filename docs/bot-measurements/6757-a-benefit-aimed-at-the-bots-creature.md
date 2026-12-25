# A benefit aimed at the bot's creature (#6757, S75)

The second half of #6757: Omo, Queen of Vesuva's everything-counter
trigger at Mortivore was read as removal (`threatsTo` presumes any
opponent's targeted item with no declared damage is), so the first
regeneration shield in seed 32022's window was still made after #6810.
Omo now declares a lasting benefit on both slots (`lasting`, ADR 0126's
amendment of 2026-12-18), and with `BenefitsNoThreat` such an item is no
threat (bot.md [Declared answers](../bot/declared-answers-adr-0142.md)).
Seed 32022 no longer reaches the window on develop (it ends on turn 10),
so the strength position `benefit-ab02fe75-2294-s3` (area `combat`) is
derived from #6810's `reshield-ab02fe75-2294-s3`: the same board, with
the shield cut from the log and Mortivore's card, and Omo's row declared
as the catalog now declares it. Today's heuristic passes; with the
switch off it regenerates (+10.14), and the pin misses it.
`benefit_threat_test.go` pins the rule, along with a declared pump spell
(no threat) and a Bolt (still a threat).

Measured on develop `fc6fbe719` plus the change, 2026-12-18 UTC, decks
from the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened, lockstep, rotation, Wilson 95% intervals, no stalls:

| run | seeds | games | result | deal pairs won both ways (this / other) |
|---|---|---:|---|---|
| head to head against `heuristic-benefitthreats`, the m3c precon table (Tricky Terrain runs Omo) | 1000–1023 | 48 | 23 / 25, 47.9% (34.5–61.7), Elo −14 (−112 to +83) | 0 / 1, 23 split |
| against the pin, curated tables | 1000–1023 | 144 | 85 / 59, 59.0% (50.9–66.7), Elo +63 (+6 to +121) | 18 / 5, 49 split |
| strength suite, rebased on develop `f0c8af5b5` | | 898 positions | 732 (develop 731 of 897), the pin 422 | |
| judged instant-speed positions | | 169 | 148 (unchanged) | |

The head to head is noise: Omo is one card of 99 in one deck. The change
is kept because it removes a clearly wrong decision with no regression in
the suite or the games.
