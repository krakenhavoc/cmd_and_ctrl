# #8591 and #8592: removal at what leaves anyway, and the life a spell takes

Found by the data118 audit (round 11, #3615 section A): 24 all-heuristic
four-seat precon games on develop `46216f990` (roll-up 121). The fix is one
commit on roll-up 122 (`de240408a`). Its measurements were made on roll-up 121.

## What changed

- **#8591, `Config.RemovalSeesLeaving`** (`heuristic/removal_leaving.go`,
  read in `cardTargetValue`; off is `heuristic-without:RemovalSeesLeaving`,
  off in `BaselineConfig`). Some opposing permanents are taken off the
  battlefield this turn by a waiting delayed trigger
  (`delayed_triggers[].removes` at `end_combat`, `end` or `cleanup`): a myriad
  copy, an encore or Echoing Assault token, a Sneak Attack creature. A
  removal, damage or steal pick at one of them is now worth only what it still
  does before it goes. Once its combat has begun, that is the combat damage it
  would deal the bot if it attacks the bot unblocked. If it attacks another
  seat, is out of combat, or has finished its combat, it is worth nothing.
  Before its combat, and when it is blocked, blocking or attacking one of the
  bot's permanents, the pick keeps its price. The reading is #7865's
  (`leavesThisTurn`, now split into `leavingHow` and its switch).
- **#8592, catalog:** 11 instants and sorceries that take a fixed amount of
  life from their caster now declare `Purpose.DamagesController` (#7056), so
  `PriceResolutionLife` charges it to the cast:
  - Infernal Grasp 2, Withering Torment 2, Swift End 2;
  - Reckless Spite 5, Wicked Pact 5 (which also gains Reckless Spite's
    `AnswerRemove`);
  - Demon's Due 2, Funeral Rites 2, Live Fast 2, Welcome the Dead 2;
  - Mordor Muster 1, Hymn of the Faller 1.

  No completeness, caveat or resolution changes.

## The two casts

| seed, round | develop | branch |
|---|---|---|
| 11800103 r7, heuristic0 at 7 life | Withering Torment at Chittering Dispatcher's myriad copy attacking it (+1.99), exiled at end of combat anyway; the 2 life the spell costs is the 2 damage it stops | the cast is held. Replaying the window, Withering Torment is held for Gonti (+7.16). In the replayed game the bot casts Aminatou on curve at r7 rather than holding 3 mana up |
| 11800102 r13, heuristic2 at 34 life | Putrefy at an encore token of Lamentation attacking it (+5.56), sacrificed at the end step anyway | Putrefy at Sanguinary Priest (+7.94), which stays |

## Measurements

| measurement | develop | branch |
|---|---|---|
| removal casts at a leaving opposing creature, data118's 24 games replayed | 2 | **0** |
| data118's 24 games replayed (seeds 11800100–11800603, lockstep, `--block-grace 0`, turn budget 40, `--oracle-text`, decision log `all`) | — | **22 of 24 identical** (winner and turn). 11800102 (same winner, round 20 instead of 26) first differs at the Putrefy window. 11800103 (heuristic3's win becomes heuristic2's) first differs at r7, where heuristic0 casts its commander with Withering Torment's 2 life now charged |
| `boteval strength --seeds 4` against the pin `7f9090ce8b6f` (curated; `work/s82-cards` dump, 35 `reversible_card` printings flattened, 2,411 art-series rows and 27 doubled `X // X` names dropped) | 14 / 24, 58.3% (38.8–75.5%), Elo +58; pairs 4 (3 / 1) / 8 split, 0 stalls (roll-up 121 `46216f990`) | **identical game by game** (24 of 24, same winner on the same turn) |
| strength suite | 2742 / 2938 | 2742 / 2938, 0 new misses |
| head to head of the switch, two seats on and two off, both deck seatings, seeds 11850000–015 (`m3c-eldrazi-incursion, lcc-blood-rites, otc-grand-larceny, dsc-miracle-worker`; lockstep, rotation, `--block-grace 0`, turn budget 40, `--oracle-text`; the #8592 declarations on both sides) | — | on 19 / 32, 59.4% (Wilson 42.3–74.5%); pairs 6 on / 3 off / 7 split, 0 stalls: noise |

## What the games can't show

Removal at a leaving creature is rare: it happened in 2 of 261 targeted casts.
The replay shows that the casts are gone and that nothing else moved, but not
that the change wins games. The switch only removes a wasted card. The
declaration bites hardest at low life, where a seat's 2 or 5 life decides
whether it survives.

Tests: `removal_leaving_test.go` covers a myriad copy at 30 and 5 life, an end-step token
attacking another seat, and the same creature before its combat. It also
covers Withering Torment at 7 life with and without the declaration.
`cards/effects/tests/l/life_rider_declared_8592_test.go` checks the 11
declarations.
