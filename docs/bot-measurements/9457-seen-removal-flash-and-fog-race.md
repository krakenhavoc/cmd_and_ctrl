# The kill and the race read seen removal, a seen flash blocker and a seen fog (#9457, S75)

Three switches: `Config.AttackReadsSeenRemoval` and `Config.AttackReadsSeenFlash`
(`heuristic/seen_attack.go`) and `Config.RaceReadsSeenFog`
(`heuristic/seen_fog.go`). The bot page is
[9457-seen-removal-flash-and-fog-race.md](../bot/9457-seen-removal-flash-and-fog-race.md).
They made no difference in games. They fix three attack decisions that ignored a
card the bot had been shown in the defender's hand.

## The windows

The table is #9262's `seenFogTable`: the bot at 8 life with a 6/6 Giant and a
2/2 Bear, seat 1 with no creatures and Plains, and seat 2's two 4/4s, which can
swing back.

| test | on | off |
|---|---|---|
| `TestKillSwingReadsSeenRemovalAndFlash` (Swords) | The Giant is declared at seat 1 (7 life). A Swords to Plowshares seen in seat 1's hand, with a Plains open, exiles the Giant, so 2 is short of 7: the Bear stays home. | The Bear joins the "all-in for the kill" (+25.25). With the Plains tapped, or the Swords unseen, both settings join. |
| `TestKillSwingReadsSeenRemovalAndFlash` (Angel) | A seen Restoration Angel with four Plains open blocks the Giant: the Bear stays home. | The Bear joins the kill. With one Plains tapped, or the Angel unseen, both settings join. |
| `TestSeenBoltTakesOnlyWhatItKills` | A seen Lightning Bolt (3 damage) takes the Bear, not the 6/6: at 6 life the Giant still kills alone, and at 7 the Bear stays home. | |
| `TestRaceReadsASeenFog` | A seen Holy Day: at 9 life the race on "6 now + 8 next" is gone. At 7 it races on "0 now + 8 next". | The race banks the 6 the fog prevents. |
| `TestSeenAttackReadsNoHiddenCard` | An unseen hand card that still carries its name and purpose, ten named Swords and Angels in the library, and another seat's hand are never read. | |

## Strength-suite positions

There are three hand-built positions, cut from the tests' tables, all gated on
`heuristic` and pinned by `suite/issue9457_test.go`. Each one is missed with its
switch off.

| position | window | on | off |
|---|---|---|---|
| `look23-seen-swords-s0` | seen Swords, Plains open, seat 1 at 7 | pass | Bear joins the kill |
| `look23-seen-flash-angel-s0` | seen Restoration Angel, four Plains open, seat 1 at 7 | pass | Bear joins the kill |
| `look23-seen-fog-race-s0` | seen Holy Day, the bot at 9, seat 1 at 13 | pass | Bear joins "8 now + 8 next", crack-back 8 against the bot's 9 |

## Head to head

`boteval strength --tables curated --seeds 24 --seed 945700 --current heuristic
--baseline heuristic-without:RaceReadsSeenFog+AttackReadsSeenRemoval+AttackReadsSeenFlash`
ran at branch `da36784f7` (on develop `59d67a2f5`, roll-up 147). That is 3 tables
× 24 deals × 2 seatings, lockstep, with rotation, and 0 stalls:

| table | games | on | off | draws | share | 95% CI | Elo |
|---|---:|---:|---:|---:|---:|---|---:|
| mono-red-aggro, simic-ramp, esper-control, mono-black-aristocrats | 48 | 24 | 24 | 0 | 50.0% | 36.4–63.6 | +0 |
| mono-green-stompy, mono-white-weenie, boros-voltron, wubrg-dragons | 48 | 24 | 24 | 0 | 50.0% | 36.4–63.6 | +0 |
| mono-blue-artifacts, izzet-spellslinger, orzhov-aristocrats, gruul-counters | 48 | 24 | 24 | 0 | 50.0% | 36.4–63.6 | +0 |
| all | 144 | 72 | 72 | 0 | 50.0% | 41.9–58.1 | +0 (−56 to +56) |

Deals the same policy won in both seatings: 0 on, 0 off, with all 72 split. Every
deck won the same number of games for each side, and the mean winning turn was
10.8 both ways. As with #9262, the curated tables rarely show the bot an
opponent's hand, so the windows are pinned by the suite positions above rather
than by games.

## Against the pin and the suite

`boteval strength --tables curated --seeds 4` against the pin (`7f9090ce8b6f`):
this branch and develop `59d67a2f5` played the same 24 games, each with the same
winner on the same turn (14 of 24, 58.3%, 95% CI 38.8–75.5, Elo +58, on both).

| suite | positions | passed | new misses |
|---|---:|---:|---:|
| develop `59d67a2f5` | 2996 | 2806 | 0 |
| this branch, switches on | 2999 | 2809 | 0 |
| this branch, the three switches off | 2999 | 2806 | 3 (the three positions above) |

## Verdict

On. The switches are neutral in games and fix three attack decisions that ignored
a card the bot had been shown:

- an all-in kill counted an attacker a seen Swords to Plowshares would exile,
- an all-in kill ignored a seen flash creature that blocks,
- the two-turn race banked this turn's damage into a seen fog.

The race reading seen removal, and an ordinary attack into a seen fog, are #9967.

## Replayed on roll-up 183 (look39)

look23's two commits (and look23-2's for #9967) were RETURNED from roll-up 150 on:
`TestRaceReadsASeenFog` and `TestAttackPlansReadSeenRemoval` failed with the
switches on and off, and `look23-seen-fog-race-s0` and
`look23-seen-swords-race-s0` agreed with their switch off. The cause was not
`GangWithoutSurvivor` but two race rules that landed since:

- `RaceSurvivesSecondCrack` (#10112): with the bot on 8 or 9 beside seat 2's two
  4/4s, the other opponents' crack-back counted twice (4 + 4, or 8 + 8 with the
  Bear sent) reaches the bot's life, so no race stood, read or not.
- `NextKillFirst` (#9813): seat 2's 8 power also finishes seat 1 on 7 before the
  bot's next turn, so no new race starts at it.

Both are right, and the heuristic code is unchanged. The race tests now use
`seenRaceTable`: seat 2's Troll is a 3/3 and the bot's life is set per case, so
the race stands without the read. The fog's positive case moves from 7 life to 8.
The two race positions put the bot on 17, where it lives through both
crack-backs, and each is again met with its switch on and missed with it off.

Re-measured on `feat/bot-r11-look39-1` `9065adbc3` (develop `615cb5c9d`,
roll-up 183): `boteval strength --tables curated --seeds 24 --seed 3939000
--current heuristic --baseline
heuristic-without:RaceReadsSeenFog+AttackReadsSeenRemoval+AttackReadsSeenFlash+AttackPlansReadSeenRemoval`,
144 games, lockstep, rotated, 0 stalls: **72 / 144, 50.0% (41.9–58.1%), Elo +0
(−56 to +56)**, all 72 deal pairs split, the same wins per deck both ways, mean
winning turn 10.7 both ways. Suite: 2874 / 3059 with 0 new misses (judged 2447 /
2632, 185 known).

Against the pin, `boteval strength --tables curated --seeds 4` (`7f9090ce8b6f`):
this branch and develop `615cb5c9d` played the same 24 games, game for game (15
of 24, 62.5%, 95% CI 42.7–78.8, Elo +89, on both). On the same 3059 positions
develop's heuristic passes 2870: the four look23 positions are the difference.
