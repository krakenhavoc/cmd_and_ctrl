# #9042: an activated sweep waits for the swing that kills (judged111, S75)

`Config.SweepAfterKillActivated` extends #6724's `SweepAfterKill`
(`sweep_after_kill.go`) to a sweep declared by an activated row of the
bot's own permanent, such as Nevinyrral's Disk. Before, the check read only cast
moves.

## The window

Judged111 seed 11110405, round 10, seat 1 (otc-quick-draw). The bot cast
Kaza, Roil Chaser for its own kill line (`lethal line: Kaza, Roil Chaser
kills heuristic3 (0 to spare)`): two 5/5 flying Dragon Elementals and a
hasty Kaza, into a seat on 9 with no creature. In the same first main
phase it activated Nevinyrral's Disk (+1.64), and the Disk destroyed all
three attackers. The seat lived, and seat 1 died in round 12.

The fix waits in three places, in the bot's own turn:

- **The first main phase and the beginning of combat.** These come before
  attackers. The wait applies when the swing, counted as `sweptSwingKills`
  counts it with nothing removed, kills a seat, and the swing after the
  sweep kills fewer. The bot plays its best land drop or passes to combat
  instead. An instant-speed Disk held in the main phase was otherwise used
  in the beginning of combat.
- **Declare attackers and declare blockers** (`sweepAfterDamage`). Once the
  attackers are declared, a sweep that removes one of them waits for
  combat damage, in response to a spell too. A symmetric sweep also takes
  the blockers that would have killed them, so after damage it still does
  everything it did before. In the replay, the Disk answered an opponent's
  Swords to Plowshares at one attacker and took the other two with it.

Replaying table T4 (seeds 11110400–407) on the branch, at seed 11110405
round 10 the bot attacks with all three. The opponent's Swords exiles one
Dragon. The other Dragon and Kaza deal 5 (seat 3 goes from 9 to 4), and
the Disk is used after damage. The other 7 games are move for move the same as develop,
and so are all 8 winners. Firing the Disk after damage, at a board the
bot leads, is #9043's question.

## Measured

| run | result |
|---|---|
| head to head, `heuristic` × 2 against `heuristic-without:SweepAfterKillActivated` × 2, rotated, 2 tables × 12 deals × both seatings (X: otc-quick-draw, m3c-tricky-terrain, lcc-blood-rites, dsc-death-toll, seeds 90421000–011; Y: the T4 table, seeds 90422000–011) | 24 / 48, 50.0% (Wilson 36.4–63.6%). Deals won by the switch in both seatings 0, by the old policy 0, split 24. 0 stalls |
| `boteval strength --tables curated --seeds 4` against the pin `7f9090ce8b6f`, develop `8c7b8652a` and the branch | 13 / 24 on both (54.2%, 35.1–72.1%, Elo +29). **The same 24 games**: the same winner on the same turn |
| strength suite | 2766 / 2958 on both (judged 2360 / 2552), 0 new misses |

Tests: `TestSwingBeforeTheDisk` covers the first main phase and the beginning of
combat, and checks that reach blockers stop the wait. `TestDiskWaitsForTheAttackersDamage`
covers declare attackers, with the switch on and off. `TestOneSidedActivatedSweepGoesFirst`
checks that a sweep sparing the attackers is used at once.
