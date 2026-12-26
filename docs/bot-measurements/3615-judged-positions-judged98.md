# Judged games, judged98: the stack and instant-speed play (#3615, S75)

18 all-heuristic four-seat games on develop `de9ffbc72` (roll-up 118),
judged on what the bot does with the stack: answering removal, holding
counters up, and end-step and combat plays. Table *t* (1–3) played 6 games
at seeds 9800000 + 100·*t* + *g*, *g* = 0–5 (`--rotate --lockstep
--block-grace 0 --decision-log --decision-log-mode all --oracle-text`,
turn budget 40, `GOMAXPROCS=1`). Decks came from the `work/s82-cards`
dump, with its 35 `reversible_card` printings flattened to their front
face and its art-series rows dropped. There were 0 stalls and 0 draws, and
games ran 7 to 26 turns.

| table | decks |
|---|---|
| T1 | esper-control, izzet-spellslinger, azorius-counters, mono-black-aristocrats |
| T2 | azorius-counters, dimir-ninjas, esper-control, gruul-counters |
| T3 | izzet-spellslinger, mono-red-aggro, azorius-counters, simic-ramp |

**How the windows were read.** Every window where the bot had a cast or an
activation on offer besides passing, and where an opponent's item was on
the stack, or it was another seat's turn, or the bot's own end step, was
pulled from the logs: 9,438 windows. Three passes read them:

- **Responses made** (167): every cast or activation at an opponent's stack
  item, read with the board and the item's targets.
- **Removal at the bot's own permanents** (73 distinct windows): an
  opponent's spell aimed at the bot's permanent or at the bot, where the
  bot passed.
- **Counters held** (196 distinct windows): the bot passed with a counter
  that could name the top of the stack.

End-step, upkeep and combat plays on another seat's turn (164 acts)
were skimmed for wrong timing and found sound: flash creatures and draw
spells at the end step before the bot's turn, removal at the end step or
on attackers.

| finding | seed, table, turn, seat | issue |
|---|---|---|
| Swan Song held while Infernal Grasp takes the bot's attacking commander Veyran (−0.10 against a pass) | 9800104, T1, turn 7, izzet-spellslinger | #8568 (fixed on `feat/bot-r11-judged98-1`) |
| Negate at an opponent's Gitaxian Probe aimed at the bot (+3.00) | 9800105, T1, turn 11, esper-control | #8571 (filed, not fixed) |

- **#8568.** `counterThreatOf` credits a counter at removal aimed at the
  bot's permanent with that permanent's board price. For its own commander
  that is the tapped body, and #7977 then takes the Bird off, so the save
  fell below a pass. `sacrificeLoss` already prices the commander's loss
  for an edict: the untapped body, `CommanderBonus` and the recast's tax.
  `Config.CounterSavesCommander` (`counter_commander.go`) adds the same
  loss to a counter's price when the countered spell removes the bot's
  own commander. That means a spell declaring "remove", not a bounce, whose
  declared damage, where there is any, kills the commander.
- **#8571.** Any player target of the bot is priced at the flat
  `CounterValue` (3.0). Gitaxian Probe declares no purpose, so it looks no
  different from a burn spell. A fix that drops the flat price for every
  undeclared spell would reach 924 catalog cards that target a player
  without a purpose, many of them harmful (Mind Rake, Mire's Malice). So
  the issue needs Probe's harmlessness declared first.
- **Seen and not filed.** The bot sometimes passes with a counter while an
  opponent's removal hits a mid-value permanent: Abrade at Thran Dynamo
  with Counterspell, at Swiftfoot Boots, at Skullclamp with Arcane
  Denial. Each is a reserve call a strong player could make either way.
  An Offer You Can't Refuse was cast 9 times, each at removal, a
  counter, a reanimation or an engine. It was held in 65 other windows
  where it could name the top of the stack, among them every ramp spell,
  rock and cantrip.

**In the suite.** Ten windows were added as `judged` positions with the
tags `instant` and `response`:

| position | what is right |
|---|---|
| `judged-e208fb75-1164-s1` | Swan Song saves the commander Veyran (#8568; passes on the branch) |
| `judged-e208fb75-1677-s0` | Counterspell at Go for the Throat aimed at the commander Y'shtola |
| `judged-d25a6262-1216-s2` | regenerate Ink-Eyes against Go for the Throat |
| `judged-e208fb75-1465-s3` | sacrifice to Warren Soultrader for a Treasure in response to Supreme Verdict |
| `judged-28749934-151-s3` | no An Offer You Can't Refuse at a Farseek |
| `judged-35494de5-183-s2` | no An Offer You Can't Refuse at a Preordain |
| `judged-bcd3d663-227-s3` | no An Offer You Can't Refuse at a Rampant Growth |
| `judged-3284135b-300-s2` | no Muddle the Mixture at a Nature's Lore |
| `judged-78dde87e-435-s1` | no Negate or Flusterstorm at a Frantic Search |
| `judged-fd7d0ae5-2411-s1` | no Negate at a Gitaxian Probe (known miss, #8571) |

The heuristic passes 8 of the 10 on develop and 9 on the branch.
`heuristic-pinned` passes 4.

## Measured: `Config.CounterSavesCommander` (#8568)

On and off are the same build, with the switch on (`heuristic`) and off
(`heuristic-without:CounterSavesCommander`).

| measurement | result |
|---|---|
| `judged-e208fb75-1164-s1` (9800104 turn 7) | develop: pass, Swan Song −0.10. Branch: Swan Song at Infernal Grasp |
| head to head, two chairs on against two off, both seatings, lockstep, turn budget 40: esper-control, izzet-spellslinger, azorius-counters, mono-black-aristocrats (seeds 8568000–007) and azorius-counters, dimir-ninjas, esper-control, gruul-counters (8568100–107) | on won 16 / 32, **50.0% (Wilson 33.6–66.4)**, Elo +0, 0 stalls. All 16 deals split: the same deck won both seatings |
| `boteval strength --seeds 4` against the pin `7f9090ce8b6f` | 14 / 24, 58.3% (38.8–75.5), Elo +58, 0 stalls; **identical to develop `de9ffbc72` game by game** (24 of 24, same winner and turn) |
| strength suite | 2746 / 2941 on the branch, 0 new misses; develop reads 2745, its one new miss the Swan Song position |

The games are noise, as expected for a window this rare: a removal spell at
the bot's commander with only a counter that pays its caster in hand. The
fix removes a clearly wrong decision, and neither the games nor the suite
regress.

`counter_commander_test.go` has three tests:

- Swan Song saves a tapped commander from Infernal Grasp. It fails with the
  switch off.
- The same removal at an ordinary tapped 2/2 still keeps Swan Song.
- A Shock that a 5/5 commander survives changes nothing.
