# A one-shot answer waits, and a Fog that makes blockers is a shield (#6719, #6770, S75)

Two judged20 windows where the bot gave up the answer it needed:
`judged-c5463711-258-s0` (Seal of Cleansing cracked at a Talisman on turn 2,
the pin holds it) and `judged-caadad97-3019-s3` (Temple Bell cast with the
Arachnogenesis mana at 2 life). `Config.OneShotAnswersWait`
(`one_shot.go`, off = `heuristic-crackanswers`) and
`Config.ShieldsMakeBlockers` (`shield_save.go`, off =
`heuristic-noblockershields`) are in [bot.md](../bot.md). Both positions pass
and leave `known-misses.txt`.

Measured again on develop `4c0cc390d` (roll-up 33) plus the change, after
#7169's `Config.ShieldsWithExtras` merged: both switches now go through one
`Policy.shieldSpell`. Decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened, lockstep, rotation, turn budget 60:

| run | games | today's side | share (95% CI) | pairs for / against / split |
|---|---:|---:|---|---|
| head to head vs `heuristic-noblockershields`, the group-hug tables (wide table 2; group-hug with mono-red-aggro, boros-voltron, simic-ramp; with mono-green-stompy, selesnya-tokens, esper-control), seeds 180000–180007 | 48 | 24 | 50.0% (36.4–63.6) | 0 / 0 / 24 |
| head to head vs `heuristic-crackanswers`, the MKC precon table (three Seal decks), seeds 180200–180207 | 16 | 8 | 50.0% (28.0–72.0) | 0 / 0 / 8 |
| head to head vs `heuristic-crackanswers`, every precon table, seeds 180800–180803 | 48 | 24 | 50.0% (36.4–63.6) | 0 / 0 / 24 |
| against the pin, curated, seeds 180600–180607 | 48 | 28 | 58.3% (44.3–71.2), Elo +58 | 6 / 2 / 16 |

Every head-to-head pair split, so neither switch changed a game result on
these deals. In a live game the four blocker Fogs also declare
`shields_controller`, which #7169's switch already reads, so
`ShieldsMakeBlockers` adds to it only for a view without that field (the
judged20 board). Strength suite on `4c0cc390d`: 1299 of 1514 against
develop's 1297, the pin 538 on both; rebased onto develop `543f0a039`
(roll-up 35 and #7271): 1323 of 1518 against its 1321, the pin 545 on
both, no new miss. `judged-73d04696-1412-s0` (#6714) is still a
miss; its label wants Rampant Growth.
