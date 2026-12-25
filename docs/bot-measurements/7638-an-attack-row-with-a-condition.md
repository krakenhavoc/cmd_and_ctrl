# An attack trigger with a condition or a counted amount (#7638, S75)

`Config.AttackRowConditions` (`attack_row_conditions.go`) and
`Config.AttackCountedDamage` (`attack_counted_damage.go`), see
[bot.md](../bot.md). The two windows #7638 had left:

| window | why it missed | with today's declaration |
|---|---|---|
| `judged-bbcc57bb-1518-s3` | Bitter Work's draw declared nothing, so Grumgully 4/4 into Omo 1/5 was a bounce-off worth nothing | attacks the judge's seat, +1.00 (the card +1.20, needed at home −0.20) |
| `judged-858221b7-1418-s3` | Giggling Skitterspike's ping declared nothing | the Skitterspike attacks, +0.30 (the ping) |

Both frozen views predate the declarations, so the suite's own copies still
miss and stay in `known-misses.txt`. `TestDeclaredAttackRowsCountTowardTheAttack`
sets the declaration on a copy; each window passes with its switch on and misses
with it off.

Seven cards declare the new fields: Bitter Work, Horizon Explorer, Soaring
Lightbringer, Jolene, Plundering Pugilist, Giggling Skitterspike, Dáin of the
Ancient Halls and Eivor, Battle-Ready.

Suite: 2391 of 2751 before and after, no new misses, and no position changed its
move. No frozen view carries the new fields, so the suite can't show an effect.

| measurement | table | seeds | games | result |
|---|---|---|---:|---|
| head to head against `heuristic-without:AttackRowConditions` | blc-family-matters, dsc-miracle-worker, blc-squirreled-away, dsc-endless-punishment | 1000–1023 | 48 | 23 / 48, 47.9% (95% 34.5%–61.7%) |
| same switch | gruul-counters, selesnya-tokens, mono-blue-artifacts, golgari-reanimator | 1000–1023 | 48 | 24 / 48, 50.0% (95% 36.4%–63.6%) |
| head to head against `heuristic-without:AttackCountedDamage` | dsc-endless-punishment, mkc-blame-game, blc-family-matters, dsc-miracle-worker | 1000–1023 | 48 | 25 / 48, 52.1% (95% 38.3%–65.5%) |

The first table holds the decks with Soaring Lightbringer and Horizon Explorer,
the second the one with Bitter Work, the third the two with Giggling
Skitterspike. No arena deck holds Jolene, Dáin or Eivor. In 70 of the 72 deals
each policy won one of the two seatings, so the switches seldom decided a game.
The games show no large loss and can't show a gain. How often a switch changed a
move was not counted.
