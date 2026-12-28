# A Food is eaten rather than die to lethal combat (#9177, S75)

`Config.LifeRowsSaveFromLethal` (`heuristic/life_save_rows.go`; the switch is in
`config_saves.go`; off = `heuristic-without:LifeRowsSaveFromLethal`). On in
`DefaultConfig`, off in `BaselineConfig`.

## The game

mkc-deep-clue-sea, seed 9100201, round 8. The bot was at 17 life with three Foods
and open mana. After its two chump blocks, 18 damage was still coming, and it
passed until it died at -1. There were two causes:

- the lethal life-gain save read casts only, so an activated ability got no credit;
- the combat damage it compared with its life left out Gisela's doubling. It read
  9 damage, not 18, so a cast would not have been credited either.

## What it does

An offered activation that declares a life gain is credited as a lethal save when
the loss about to come kills the bot and the gain outlives it.

- **The loss** is the combat damage still to be dealt, with damage amplifiers,
  first and double strike, trample and earlier blocks counted, plus the stack's
  declared loss.
- **No more than needed.** Only a step of the shortest line of gains that its mana
  pays for is credited, one at a time: the bot reads its new life total before the
  next one.
- **Not when it can't help**: all the gains together fall short, the bot can't gain
  life, or it dies to commander damage or poison.
- **Not too early.** Combat damage counts only once the bot's blocks are settled:
  from declare blockers, or at declare attackers when it has no creature to block
  with.

## Decision points

The three captured windows of that combat are fixtures of
`life_save_rows_internal_test.go`.

| window | switch off | switch on |
|---|---|---|
| declare attackers, blocks still open | pass | pass |
| declare blockers, after the blocks | pass | eats one Food |
| after first strike | pass | eats one Food |

`TestARunnerEatsTheFoodsThatSaveIt` plays a combat of 10 damage through the real
runner and engine. The bot has three Foods, and with a creature it blocks one of
the two attackers.

| life | creatures | Foods eaten in combat | step | life after combat |
|---:|---:|---:|---|---:|
| 9, switch off | 0 | 0 | | -1 |
| 9 | 0 | 1 | declare attackers | 2 |
| 6 | 0 | 2 | declare attackers | 2 |
| 1 | 0 | 0, three are not enough | | -9 |
| 4 | 1 | 1 | declare blockers | 2 |

The whole game was also replayed from its seed with the switches on. The bot
passed at declare attackers, ate one Food after its blocks, went 17, 20, 10, 2 and
survived the combat. It was out of the game by round 10.

## Suite and games

| run | result |
|---|---|
| `boteval strength --no-games`, this switch and #9176's off | 2769 / 2960 |
| the same, both on | 2769 / 2960, the same misses |
| head to head, both on against both off | 24 / 48, 50.0% (Wilson 95% 36.4–63.6); all 24 deals split; 0 stalls |

The head to head measures this switch together with #9176's
(`heuristic-without:LifeRowsSaveFromLethal+DoomWaitsForWard`), 24 games on each of:

- mkc-blame-game, mkc-deep-clue-sea, mkc-revenant-recon, mkc-deadly-disguise
- dsc-endless-punishment, dsc-miracle-worker, dsc-death-toll, dsc-jump-scare

Seeds 9177000–9177002, 9177010–9177012, 9177020–9177022 and 9177030–9177032, both
seatings. The games show no regression and can't show a gain this rare. How often
the switch fired in them was not counted. The Scryfall dump held only the cards of
the built-in decks.

## Left alone

The save for casts (`DrawSavesFromLethal`) still leaves damage amplifiers out.
