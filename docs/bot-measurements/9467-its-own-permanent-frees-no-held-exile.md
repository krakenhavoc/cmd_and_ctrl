# Its own permanent frees no held exile (#9467, S75)

2026-12-28 UTC, develop `0b5e98ee3` plus this change. Switch:
`Config.OwnPickKeepsHold` (`heuristic/own_pick_hold.go`, in `config_answers.go`; off =
`heuristic-without:OwnPickKeepsHold`). On in `DefaultConfig`, off in `BaselineConfig`.

Card data: a partial dump (one printing of each arena deck's card, its tokens and
the basics). Both of the issue's boards still came up on its seeds. The first is move
for move the issue's; the second game had drifted by then.

## Board and cause

| seed | window | alone | with its own permanent | played |
|---|---|---:|---:|---|
| 13571201 | turn 13, 3 life | Esix +6.14, held | Swiftfoot Boots and Esix +5.54 | the second, in a plan at +10.88 |
| 13571001 | turn 11, 18 life | Vampire Demon token +1.21, held | Arcane Signet and the Demon +3.71 | the second |

**The issue's cause was wrong.** The loss of the bot's own permanent was charged
(Boots 0.6, Signet 1.0). Two other rules went wrong:

- **The hold.** Instant removal waits for an opponent's turn only when every pick is an
  opponent's. A pick of the bot's own ended the hold, so the plan was offered the worse
  cast and not the better one.
- **The token share.** One removal spell at one token keeps part of its price
  (`TokenRemovalShare`). The Signet made it two picks, and the Demon was priced in full.

Both now ignore a pick of the bot's own that the cast removes and could have left out.
The face-down 2/2 was also never counted for the bot. It now is, for its own creature
named beside another pick, or for any permanent of its own the stack already takes.

Unexplained Absence is the only catalog card with a declared return and a clause for
each player. The other spells that declare a return have one clause, so an own pick of
theirs is the whole cast: it keeps its price as a loss. Cavalier of Dawn's enter trigger
("up to one target nonland permanent", a 3/3 Golem back) was already priced that way: in
a probe its own Sol Ring was -2.00, and its own 2/2 +1.45.

## Tests

`own_pick_hold_internal_test.go`, on the two recorded windows:

- `TestOwnPermanentIsNoReasonToSpendAHeldExile`: with the switch off the bot makes the
  games' casts; with it on neither exiles its own permanent.
- `TestOwnRockOrEquipmentIsWorthMoreThanTheCloak`: the own slot is worth less filled.
- `TestDoomedOwnPermanentIsStillCloaked`: Kaust under an opponent's Murder is cloaked.
- `TestOwnTokenOrPacifiedCreatureIsWorthCloaking`: its own 1/1 token, or a creature an
  Aura stops, is worth naming, but doesn't let the held cast go.

Replaying the issue's eight games with the switch on, no Unexplained Absence took a
permanent of its caster's.

## Strength suite

`strength --no-games`, 2967 positions with the two new ones (`own-exile-*`): 2777 on,
2776 off. One position goes the other way, `judged-16bc5ac0-1606-s0`. The bot used to
exile Gonti there only because a pick of its own Clue let the card go. It now casts
Pendant of Prosperity with 3 of its 11 mana and holds the Absence. The label's note
calls holding fine but its list doesn't have that cast, so it is a known miss.

**Head to head**, the six switches of #9463, #9465, #9466, #9467, #9468 and #9470 on
against all six off, partial card dump, seeds 9463000–9463023, 0 stalls:

| table | games | switches on | 95% CI |
|---|---:|---:|---|
| `blc-peace-offering`, `m3c-tricky-terrain`, `m3c-eldrazi-incursion`, `otc-quick-draw` | 48 | 25 (52.1%) | 38.3%–65.5% |
| `mkc-deadly-disguise`, `mkc-blame-game`, `lcc-blood-rites`, `lcc-veloci-ramp-tor` | 48 | 24 (50.0%) | 36.4%–63.6% |
| both | 96 | 49 (51.0%) | 41.2%–60.8% |

No difference detected. In 45 of the 48 deals the same chair won both seatings, so the
switches rarely decided a game, and how often each one fired was not counted.
