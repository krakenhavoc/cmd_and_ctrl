# The kill and the race read seen removal, a seen flash blocker and a seen fog (#9457, S75)

Part of the #8362 look-ahead series, under ADR 0247 §3, after #9262
([9262-a-seen-fog-or-wipe.md](9262-a-seen-fog-or-wipe.md)). The bot reads
only the cards of a defender's hand that its seat has been shown
(`KnownByYou`). These attack windows read them now, each behind its own
switch, on in `DefaultConfig` and off in `BaselineConfig`:

| switch | file | what it reads |
|---|---|---|
| `AttackReadsSeenRemoval` | `seen_attack.go`, `combat.go` | `lethalPushAs` prices an all-in swing at a seat without the attackers its seen instant-speed removal takes (a spell that declares `remove` and targets a creature, a permanent or any target). Each spell takes the biggest attacker it can hit: not one with hexproof or shroud, and for damage removal (Lightning Bolt) only one its damage kills. Spells are taken cheapest first while the seat's open mana pays for all of them, colour by colour. |
| `AttackReadsSeenFlash` | `seen_attack.go`, `combat.go`, `race.go` | A seen flash creature the seat's open mana pays for is one more untapped blocker for the all-in kill and for the two-turn race's NOW. The race's NEXT and crack-back still read the battlefield. |
| `AttackPlansReadSeenRemoval` (#9967) | `seen_attack.go` (`raceWithoutSeenRemoval`), `race.go`, `attrition.go`, `attack_wide.go` | The two-turn race, the attrition search's first exchange and the wide swing (`wideValue`) read the same seen removal. They read it on a copy of the state where the attackers it takes are gone, the way a borrowed creature is (`raceStays`): out of NOW and NEXT, and not home for the crack-back. The whole swing is still sent. All three have to read it together. With only the race reading it, the same swing came back from attrition, and then from the wide swing. |
| `AttackPriceReadsSeenFog` (#9967) | `seen_fog_attack.go`, `combat.go`, `attack_wide.go` | An ordinary attack declared now at a seat with a seen castable fog keeps no gain from its damage (the lower of 0 and its block price) and adds nothing that rides on the damage connecting (threat scale, focus, crown, hit triggers, next turn's kill, the commander track). Its cost at home still counts, so a needed blocker stays home, and the wide swing skips the seat. |
| `RaceReadsSeenFog` | `seen_fog.go` (`fogRace`), `race.go` | The two-turn race counts no damage this turn and no deaths at a seat with a seen castable fog (`seenFog`, #9262): NOW is 0, and NEXT is every attacker into the defender's whole board. Boards the attrition search looks at on later turns (`laterTurn`) don't read the fog, since it will have been cast. |

The three reads each count the seat's whole open mana: a seat holding a fog,
a removal spell and a flash creature is read as able to cast any one of them.

The fair-play test (`seen_attack_internal_test.go`) never reads a hand card
without `KnownByYou` (even one that carries its name and purpose), a library
of named removal and flash creatures, or another seat's hand.

Not covered yet: a one-attacker price ("lethal, unblockable") at a seat with seen
removal still counts the attacker the removal takes.

Measurements: [`../bot-measurements/9457-seen-removal-flash-and-fog-race.md`](../bot-measurements/9457-seen-removal-flash-and-fog-race.md) and [`../bot-measurements/9967-attack-plans-read-seen-removal.md`](../bot-measurements/9967-attack-plans-read-seen-removal.md).
