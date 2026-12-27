# Harmful counters on the teammate's creature (#8620, S75)

At a Two-Headed Giant table the bot put Bounty Board's bounty counter on its
teammate's commander. When that creature dies, each of its controller's
opponents draws a card and gains 2 life, so the payout goes to the other team.
Yawgmoth's -1/-1 counter went at the teammate's creature the same way.

**Change.** `Config.TeamLosses` now covers a declared harm that lasts (a mark or
-1/-1 counters), a -1/-1 counter trigger with no declared targets, and a harm
until end of turn. Each is charged at the teammate's creature as at the bot's
own. There is no new switch: `heuristic-without:TeamLosses` turns it off with the
rest. Without a teammate nothing changes.

**Games.** `boteval arena --two-headed-giant --rotate --lockstep`, four
`heuristic` seats, six games a table, on roll-up 126 before and after the change.
The count is of activated rows declaring a lasting harm, from the decision logs.

| Seeds | Decks | Rows used, before | At the teammate | Rows used, after | At the teammate |
|---|---|---:|---:|---:|---:|
| 12160200–205 | `lcc-blood-rites, mkc-deep-clue-sea, otc-grand-larceny, blc-animated-army` | 6 | 5 | 8 | 0 |
| 12160300–305 | `atraxa-superfriends, lcc-blood-rites, mkc-deadly-disguise, golgari-reanimator` | 2 | 2 | 2 | 0 |
| 12160100–105 | `m3c-graveyard-overdrive, m3c-creative-energy, m3c-eldrazi-incursion, m3c-tricky-terrain` | 0 | 0 | 0 | 0 |

The first table is the reported one. On roll-up 123 it shows the reported moves:
Bounty Board at Morska on turns 8 and 9 of seed 12160203, at +0.68 and +0.76. The
strength suite passes with its known misses unchanged.

**What the games cannot show.** All seats play the same bot, and 18 games are too
few to measure a win rate. The -1/-1 trigger and the harm until end of turn did
not come up; unit tests cover both. The bot still picks the teammate's
permanents where the engine offers a teammate as an opponent (Decimate-style
"controlled by the first opponent after you"), which is the engine's part of
#8521.
