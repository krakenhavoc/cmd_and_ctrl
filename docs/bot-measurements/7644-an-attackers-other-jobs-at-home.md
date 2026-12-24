# An attacker's other jobs at home (#7644, S75)

`Config.AttackKeepsHomeJobs` (`attack_home_jobs.go`, [bot.md](../bot.md)). The
crack-back charge on an attacker (`keepValue`, and `swingHomeCost` for a wide
swing) counted only the life its absence costs. It is now the largest of that
and three more: the bot's planeswalkers that live through an opponent's whole
swing only with the attacker home, the poison that gets through without it
priced on the poison track, and a {T} ability offered in the window that the
bot would use before it untaps.

| window | before | now |
|---|---|---|
| `judged-dc1b6652-854-s1` | Zinnia attacks for 1 at +0.42, charged 0.16 for the life she guards | passes: without her each opponent's swing kills the 2-loyalty Jace |
| `judged-4549bac8-1740-s3` | the Pest attacks for 1 at +0.15, charged 0.46 | passes: it is the only blocker for the infect Hydra at 5 poison |
| `judged-60db2b8c-505-s1` | Kaust attacks for 2 at +0.33 | still a miss |

Kaust's ability declares no purpose, on the card or in the frozen view, so the
bot prices it at the flat `ActivateBase`. That is under `InstantThreshold`, the
bar in the attack window, and after combat the ability has no target. The bot
would keep Kaust home and never use him. Two versions that passed the position
(reading the ability's text, and declaring Kaust last) were dropped for that.
The way there is to declare what the ability does on the card, and then a
position captured with it.

| suite (2637 positions, develop `cdb6d8717`) | before | after |
|---|---:|---:|
| judged | 1790 / 2255 | 1792 / 2255 |
| all | 2172 | 2174 |
| new misses | 0 | 0 |

Head to head against `heuristic-without:AttackKeepsHomeJobs`, seeds 2000–2007,
each deal played twice with the chairs swapped:

| table | games | wins |
|---|---:|---:|
| jund-landfall, atraxa-superfriends, group-hug, dimir-ninjas | 16 | 9 |
| mono-green-stompy, mono-white-weenie, boros-voltron, wubrg-dragons | 16 | 8 |
| mono-blue-artifacts, izzet-spellslinger, orzhov-aristocrats, gruul-counters | 16 | 8 |
| all | 48 | 25 (52%, Wilson 38–66%) |

In 23 of the 24 deals the same chair won whichever side had the switch, so
these games show no regression and no gain: they can't tell a small effect
from none. The Scryfall dump held only the cards of the built-in decks.
