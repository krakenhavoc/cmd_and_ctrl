# Mirror Entity's team X/X (#6693, S75)

`Config.PriceTeamBaseX` and the `TeamBaseX` purpose flag are described in
[bot.md](../bot.md#mirror-entitys-team-xx-6693-s75). Found by #3615's round-9
pass on priority windows: 48 decision-logged four-seat games on develop
`800e46342` (curated tables A–C, seeds 12000, 12100, 12200, and wide tables
D and E, seeds 12300 and 12400; `--rotate --lockstep --block-grace 0`; decks
from the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened), 2026-12-17 UTC.

Mirror Entity is in mono-white-weenie and boros-voltron (table B). In table
B's 10 logged games it was activated 12 times, every one before blockers:
in the draw step (4), the first main phase (7) and the beginning of combat
(1), once for X=1 on a team an earlier activation had made 9/9. Re-deciding
those windows with the flag set on the row turns all 12 into passes. In 8
new logged games with the change (seeds 12100–12107), it was activated 3
times: twice after blocks with the bot's creatures blocking, once with an
attacker no defender could block.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-nobasex`, table B | 1000–1047 | 96 | 48 / 48, 50.0% (40.2–59.8), Elo +0 (−69 to +69) | 1 / 1, 46 split |

The games cannot tell it from noise. It removes a clearly wrong decision
(the X=1 shrink) and stops the pump being shown before blocks. The strength
suite gains three `team-base-x-*` positions (gated): today's heuristic
passes all three and the pin two, and no other position changes. The frozen views predate the row's flag, which is set in them as a
live view now carries it.
