# Damage prevented only to you, in smart auto-pass (#7313, S75)

**Change.** A prevention of damage only to its controller
(`Purpose.PreventsOnlyDamageToYou`) matches `prevent` only where a threat
could damage that player, read from the declared
`Purpose.DamagesUntargetedPlayer` where the target doesn't show it
([ADR 0009](../decisions/0009-smart-priority-autopass.md), amendment of
2026-12-23). It has no config switch: it is a rule of the server's auto-pass,
and the bots don't read it.

**Games.** `boteval arena --autopass`, 12 four-player games, heuristic in every
seat, on blc-peace-offering, blc-family-matters, mkc-blame-game and
mkc-deadly-disguise, seeds 731300 to 731311, `--rotate --lockstep
--block-grace 0`. Develop `051e36d301` against the same plus this change.

| | develop | with the change |
|---|---:|---:|
| priority windows | 22,422 | 22,422 |
| stops | 2,526 | 2,517 |
| outside the seats' own main phases: stops | 514 | 505 |
| false stops there | 469 | 460 |
| of those, held by a matched answer | 87 | 78 |
| missed answers | 17 | 17 |
| threat-lens possible misses | 200 | 208 |
| false stops with Riot Control the answer | 15 | 9 |

Every game ended on the same turn in both runs, so no win rate is given: the
seats are asked in every window and don't use auto-pass. The strength suite was
not rerun on this base.

**Kept**: nine fewer stops where the bot did nothing, and no new missed answer.

**What the games cannot show.** The bot answers with these cards rarely, so
"missed" is a weak check that a real prevention is never passed. The eight more
threat-lens possible misses were read one by one, and none could damage the
player holding the prevention: five are that player's own attack, two are a
spell aimed at one creature (Path to Exile, Martial Impetus), and one is a
pair of goad triggers while attackers are declared, before blocks.
