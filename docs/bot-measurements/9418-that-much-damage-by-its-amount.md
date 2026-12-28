# "That much damage" by its amount (#9418, S75)

2026-12-28 UTC, on `7eb4a4be8` (develop with #9393) plus the branch. Switch:
`Config.PriceTriggerDamage` (`heuristic/trigger_damage.go`, in `config_answers.go`; off
= `heuristic-without:PriceTriggerDamage`). On in `DefaultConfig`, off in
`BaselineConfig`. What it does:
[bot/9418](../bot/9418-that-much-damage-by-its-amount.md).

## The issue's game

`boteval arena --seed 9410020 --games 2`, first game, seat 2, turn 9. Boros Reckoner was
dealt 2. Replayed before and after the change, the same prompt came up; after it, the
prompt carries `trigger_damage: 2`.

| | the 2 damage goes at |
|---|---|
| before | Brightcap Badger 3/4, which lives |
| after | Nissa, Who Shakes the World on 1 loyalty |

## Games

| run | result |
|---|---|
| `strength --no-games`, before, after and with both switches off | 2773 / 2964 each, no new misses |
| this switch and #9417's on against both off, 48 games | 25 / 48, 52.1% (95% CI 38.3%–65.5%); 23 of 24 deals split |

The games are one run for the two switches; its decks, seeds and card data are in
[9417](9417-a-steal-its-row-says-is-brief.md). The table holds Boros Reckoner, Brash
Taunter and Wrathful Raptors.

**No strength result.** The rule fires rarely, so the games check for regressions and
nothing more. The suite can't show the rule: its recorded prompts carry no amount.

**Left as it was.** Other triggers deal "that much" to a target without declaring it:
among them Satyr Firedancer, Chandra's Incinerator, Mordant Dragon, Questing Beast and
Aether Revolt. The same declaration would fit those whose event carries the amount;
each needs checking.
