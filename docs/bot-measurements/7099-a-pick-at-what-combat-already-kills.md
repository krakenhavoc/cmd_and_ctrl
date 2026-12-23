# A pick at what combat already kills (#7099, S75)

`Config.PriceCombatDoom` (`combat_doom.go`, described in [bot.md](../bot.md))
prices a removal or damage pick at an opposing creature that the bot's
creatures in combat with it still deal lethal damage this combat at
nothing. Off, the arena's `heuristic-nocombatdoom`.

`judged-02507ae5-587-s1` (Boros Reckoner's damage at the Kellogg that
Ainok Survivalist's regular damage kills, over the unblocked Olivia)
passes and leaves `known-misses.txt`. `TestReckonerSkipsWhatCombatAlreadyKills`
reproduces the old pick, and `TestCombatDoomReadsTheDamageStillToCome`
covers first strike, double strike, deathtouch and indestructible.

| measurement | tables | seeds | games | result |
|---|---|---|---:|---|
| head to head against `heuristic-nocombatdoom` | precon (all six) | 136000–136011 | 144 | 72 / 144, 50.0% (41.9–58.1), Elo +0; every deal split |
| against the pin, with this and the Saga change below | precon | 136200–136203 | 48 | 28 / 48, 58.3% (44.3–71.2), Elo +58; pairs 6 / 2 / 16 split |
| against the pin, develop `2fa3864fc` | precon | 136200–136203 | 48 | 28 / 48, the same winner and length in all 48 games |

The windows are rare, so the games cannot tell it from noise. It is kept
because it removes a clearly wrong pick. The suite goes from 1016 to 1017
of 1143 on develop `2fa3864fc`, with no new miss.
