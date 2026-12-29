# A free plus before a permanent cast (#9994 part 2, S75)

bot331, round 11. Branch `feat/bot-r11-bot331-1`, on develop `02bf55c8a`
(roll-up 166). Part 1 of #9994 is bot311's `feat/bot-r11-bot311-3`.

## The change

`loyalty_before_cast.go`: `Config.LoyaltyBeforeCast` (#7088) made a free plus
loyalty ability before an instant or a sorcery only. Now it also goes before a
permanent spell when all of these hold:

- a live opponent (not a teammate) has a card in hand and mana open;
- the plus targets nothing, offers no modes, and its declared purpose is only
  draws, discards, scry, surveil, self-mill and life (Ugin, Eye of the Storms's
  +2, Teferi's loot, Lord Windgrace's +2);
- the permanent's rows don't read a loyalty ability, a draw, a discard, a scry,
  a surveil or a life gain ("whenever you …").

A plus that makes tokens or puts counters still yields to the ranking (Ajani's
counter on the new creature, Anointed Procession before Elspeth's Soldiers), as
do the existing exceptions (a dearer ability of the same walker, a loot that
waits for a land, an untap that waits for what the cast taps).

It reads `LoyaltyBeforeCast`. The dedicated switch
(`LoyaltyBeforePermanentCast`) belongs in `config_plan.go`, which the pricing
lane holds this round, so the exact change is posted on #9994. The measurements
below used that switch in a local build.

## Tests

- `TestSelfContainedPlusBeforeAPermanentCast9994`: Ugin, Eye of the Storms on 7
  with Liliana, Dreadhorde General in hand. With an opponent's lands open the
  +2 goes first; tapped out, or with a token-making +2, the cast stays first;
  with `LoyaltyBeforeCast` off the cast stays first. Passes with `-count=20`.
- Strength position `loyalty-before-cast-33554ed7-3658-s0` (seed 13310103,
  turn 16): Ugin, Eye of the Storms's +2 before Nissa, Who Shakes the World with
  six opposing lands open. Develop casts Nissa (the reject label); the branch
  casts Skullclamp, which costs nothing there, and then the +2 (both accepted).
  The pin casts Teferi, Master of Time (a miss).

## Measurements

Wide table, `--decks jund-landfall,atraxa-superfriends,group-hug,dimir-ninjas
--rotate --lockstep`, seeds 13310100–13310131, played twice: the branch in
chairs 0 and 2, then in chairs 1 and 3, so each deal is played by both policies.

| | games | branch wins | rate | Wilson 95% |
|---|---:|---:|---:|---|
| head to head | 64 | 33 | 51.6% | 39.6–63.4% |

Pairs (the same deal, both seatings): the branch won both 4, develop won both 3,
the same deck won both 25 (12 of them on the same turn). 0 stalls, 0 draws.

`boteval strength --no-games` against the pin: develop 2830 / 3017, the branch
2831 / 3018 (the new position), 0 new misses on both.

The games can't show the change's gain: it reaches few windows (develop's seats
cast a permanent over an offered self-contained plus in 50 windows of the first
run's 32 games, some of them with no opponent's mana open), and bot opponents
rarely hold an instant for a walker. It is kept because it removes
a clearly wrong order (the position) with no measured regression. The arena runs
used `--no-tally`, so they add no tally file.
