# #9911: a held draw instant doesn't strand an answer in hand

bot285, #3615 round 11, section A. Branch `feat/bot-r11-bot285-1` on develop
`21c1af6109`.

## What changed

`Config.EndStepDrawKeepsAnswers` (`eot_draw_answers.go`) is on in
`DefaultConfig` and off in `BaselineConfig`. `endStepDraw` (`eot_draws.go`,
#6593) holds a lone draw instant in the bot's own main phase for the end step
before its turn, except when the land drop is open with no land in hand, or
when the draw leaves `eotDrawSpare` (2) mana or more. With the switch on,
neither exception applies when the mana left after the draw can't pay for
another instant-speed card in hand (an instant, or a card with flash) that the
open mana pays now. A draw instant in hand is not such a card. The hold is a
pass: the draw stays in hand, and ADR 0126 §5's leftover window casts it in the
end step if the answer wasn't needed.

## Why

bot285's instant-speed audit played 48 all-heuristic games on develop
`f0af99011` (six tables, seeds 28510100–607, lockstep, rotated, decision log
`all`). Two of the lone draw casts in the bot's own main phase stranded an
answer:

| seed | turn | seat | cast | stranded |
|---|---|---|---|---|
| 28510104 | 6 | mono-blue-artifacts, 7 of 7 lands open, land played | Fact or Fiction (+1.80): 3 left, the spare-mana exception | Aetherize |
| 28510102 | 14 | esper-control at 5 life, 5 of 13 lands open, no land in hand | Fact or Fiction (+0.45): 1 left, the land-drop exception | Aetherize, Go for the Throat, Counterspell, Mortify |

Both windows are tests (`TestADrawLeavingSpareManaKeepsAetherizeUp`,
`TestADrawForTheLandDropKeepsTheAnswersUp`). The strength suite's
`judged-ff35719f-804-s2` (#6770: Fact or Fiction over Aetherize at 39 life) is
now held by this switch as well as by `AttackBounceSweepsBoard`, so
`TestAetherizeIsHeldOverFactOrFiction` checks that either one alone holds it.

Replaying curated table 1's eight audit deals (seeds 28510100–107) on the
branch: 28510104's Fact or Fiction now goes in the end step of turn 7, before
its controller's turn, and 28510102's on turn 14 likewise. 28510103's turn-12
Fact or Fiction is still cast, because it is paid with Treasures that
`manaAvailable` doesn't read. That is filed as #9922.

## Games

Head to head: two seats with the switch against two seats with
`heuristic-without:EndStepDrawKeepsAnswers`. Each deal was played in both
seatings (`on,off,on,off` and `off,on,off,on`), rotated, lockstep,
`--block-grace 0`, turn budget 40, the `work/s82-cards` dump with its
`reversible_card` printings flattened. Every table holds Fact or Fiction, Dig
Through Time or Mystic Confluence beside counterspells and Aetherize.

| table | seeds | games | switch on won |
|---|---|---:|---:|
| esper-control, izzet-spellslinger, mono-blue-artifacts, group-hug | 28511000–031 | 64 | 32 |
| azorius-counters, dimir-ninjas, esper-control, izzet-spellslinger | 28511100–131 | 64 | 31 |
| mono-blue-artifacts, esper-control, simic-ramp, wubrg-dragons | 28511200–231 | 64 | 33 |
| **all** | | **192** | **96 (50.0%, 43.0–57.0%)** |

Pairs (the same policy won both seatings of a deal): on 4, off 4, split 88.
Every game had a winner, and there were 0 stalls.

## Strength

`boteval strength --seeds 4` against the pin `7f9090ce8b6f`, run on develop
`21c1af6109` and on this branch. Both played **the same 24 games**: 15 of 24,
62.5% (42.7–78.8%), Elo +89 (−51 to +229). The suite scored **2799 of 2988 on
both, with 0 new misses**, and `--current heuristic-without:EndStepDrawKeepsAnswers`
scores the same 2799.

## Verdict

Kept. The games are within noise, as expected of a rule that bit in two windows
of the 48 audit games. It removes a clearly wrong main-phase tap-out: a draw that
gains a land drop or two spare mana, while it costs the answer the opponents'
turns need. Nothing regressed in the games, the pin or the suite.
