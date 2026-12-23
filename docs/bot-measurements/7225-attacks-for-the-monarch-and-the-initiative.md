# Attacks for the monarch and the initiative (#7225, S75)

`Config.AttackForCrown` (docs/bot.md, "An attack for the monarch or the
initiative") prices an attack at the seat holding the monarch or the
initiative that is expected to connect at `Config.CrownCards` (2) cards a
crown, once per combat. `heuristic-crownblind` is the switch off.

**The audit table.** No arena table has more than one monarch card
(Court of Locthwain in otc-grand-larceny), so the audit and the head to
head used the otc precon table with monarch and initiative cards swapped
into the first mainboard slots of each deck, in a local file that is not
committed (the list is in #7225). In 16 all-heuristic games on develop
`38a03a4e0` (seeds 310000–310015) the bot sent 16 attacks at another seat
while the monarch had nothing untapped and the same attacker was offered
an attack at it, and 19 for the initiative.

**Unit tests.** `crown_attack_test.go`: with three open seats the attack
goes at the monarch's (or the initiative's) seat, which is last in the
threat order and is not chosen with the switch off; a blocker that can
take the attacker, a creature of the bot's already attacking the holder,
and the bot holding the monarch itself leave the choice as the switch off.

**Games.** Develop `38a03a4e0` plus the change, 2026-12-22 UTC, decks
from the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened, lockstep, rotation, turn budget 60, Wilson 95% intervals, no
stalls.

| run | tables, seeds | games | result | paired |
|---|---|---:|---|---|
| head to head against `heuristic-crownblind` | the audit table, 330000–330023 | 48 | 25 / 23, 52.1% (38.3–65.5), Elo +14 | 5 / 4, 15 split |
| against the pin | curated, 350000–350007 | 48 | 27 / 21, 56.2% (42.3–69.3), Elo +44 | 5 / 2, 17 split |
| head to head against `heuristic-crownblind` | lcc precons (two Regal Behemoths), 360000–360015 | 32 | 16 / 16, 50.0% (33.6–66.4), Elo +0 | 0 / 0, 16 split |

The curated tables hold no monarch or initiative card, so the pin run
plays the same games as develop. The suite is unchanged: 1140 of 1308, no
new miss (judged 775 of 943). Replaying the audit's 16 seeds with the
change (and #7226's block), the rule fired on 54 attack decisions, and
attacks past an open monarch fell from 16 to 9 and past an open
initiative holder from 19 to 8. What is left are swings a two-turn race,
the attrition plan or an all-in kill decides as a whole, which price
seats, not crowns. The switch is kept for the wrong decision it removes,
with no regression in games or the suite.
