# A cast waits for the bot's own mana rock (#8035, S75)

`Config.CastWaitsForOwnManaSpell` (`own_mana_spell.go`) extends #6696's
`CastWaitsForOwnStack`. The wait now also covers the bot's own permanent
spell whose card has a mana ability, such as a rock or a dork, but never a
land.

## The miss

judged68 (#3615) caught it in `judged-257c4622-761-s3` (seed 6868107, T1,
round 5). heuristic3 (dsc-endless-punishment) cast Thran Dynamo. With the
Dynamo alone on the stack, it cast Abrade at Savvy Trader, paying with its
Swamp and Commander's Sphere. Once the Dynamo resolved, the Swamp, the
Sphere and the Dynamo would have made the 5 mana for The Lord of Pain,
which was in hand. Instead it sacrificed the Sphere to draw, and the Lord
was not cast that turn.

The suite position rejects the Abrade and accepts the pass. With the switch
on, the bot passes.

The same switch makes `judged-668cd9fa-909-s0` (#7420, judged39) pass, so
its known-miss file is deleted. There, the bot's own Llanowar Elves is on
the stack, and the judge passes rather than cast Suffer the Past.
`TestSufferThePastIsNotAimedAtItsOwnGraveyard` turns the new switch off,
so it still reads that cast's own price.

## Measurements

Every run is on develop `9f717eed6` plus the branch. The settings are
lockstep, rotation, `--block-grace 0`, turn budget 40 and `GOMAXPROCS=1`,
with the `work/s82-cards` dump and its 35 `reversible_card` printings
flattened.

- **Head to head.** Two seats with the switch and two without
  (`heuristic-without:CastWaitsForOwnManaSpell`), in both seatings, on
  judged68's T1 and T3 lineups. Seeds 6868700–707 and 6868900–907, 32
  games.
  - The result is 16 / 32 (50.0%, Wilson 33.6–66.4).
  - Every deal was won by the same chair in both seatings: 0 deals won by
    the same policy, 16 split. The switch never changed a game here.
- **Replay of judged68's own deals**, with all seats on, against the
  logged games, which were all off:
  - T1 (seeds 6868100–107): 3 of 8 games played out differently.
    - 6868107 holds the judged window. The same seat won, on turn 9
      instead of 11.
    - 6868105 had the same winner.
    - 6868101 had a different winner.
  - T3 (seeds 6868300–307): all 8 games were identical.
- **`boteval strength --seeds 4`** (curated) against the pin, develop
  against the branch, was identical. Both were 16 / 24 (66.7%, 46.7–82.0%),
  Elo +120, pairs 5 / 1 / 6 split, 0 stalls.
- **The suite** goes from 2561 / 2784 for develop's heuristic to
  2563 / 2784, counted on the branch's suite, which includes the new
  position. The two positions gained are the new one and
  `judged-668cd9fa-909-s0`, and no other position changes. The pin passes
  840.
