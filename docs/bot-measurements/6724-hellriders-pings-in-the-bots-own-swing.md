# Hellrider's pings in the bot's own swing (#6724, S75)

Hellrider deals 1 damage to the player each attacker attacks, before
blocks; `Config.AttackPings` (bot.md
[Hellrider's pings in the bot's own swing](../bot.md#hellriders-pings-in-the-bots-own-swing-6724-s75))
counts it in the bot's swing. `attack-pings-1a64776a-1546-s0` is the
logged window from the head to head below: Hellrider's five pings and
the 5 that two blockers cannot stop kill a seat at 7, where the bot
without the pings sent Purphoros at the other opponent. It passes with
the change and fails without it.

`attack-pings-c40a093d-1069-s3` is #6868's own window, re-captured on
develop `2414d1280` (table A, seed 11007, the seating of game 7 of the
round-11 run: `heuristic-pinned,heuristic,heuristic-pinned,heuristic`
with simic-ramp, esper-control, mono-black-aristocrats and
mono-red-aggro, lockstep, `--block-grace 0`). At turn 7, seq 1069,
Hellrider and five Goblins face one blocker at each seat; today's
heuristic sends the swing at Tatyova's seat (`a swing of 6 at a seat
with fewer blockers, 7 through`) and the pin passes.

Measured on develop `11a61a107` plus #6724's attack-pump slice and this
change, 2026-12-18 UTC, decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened, lockstep, rotation, Wilson 95%
intervals, no stalls. Hellrider is in mono-red-aggro alone, on curated
table A, so the runs are there.

| run | games | result | deal pairs won both ways |
|---|---:|---|---|
| head to head against `heuristic-noattackpings`, table A, seeds 1000–1047 | 96 | 47 / 49, 49.0% (39.2–58.8), Elo −7 | 0 / 1, 47 split |
| against the pin, table A, seeds 1000–1023, with the change | 48 | 34 / 14, 70.8% (56.8–81.8) | 11 / 1 |
| against the pin, table A, seeds 1000–1023, without it | 48 | 34 / 14, the same 48 games | 11 / 1 |
| all four seats on one build, table A, seeds 1000–1015 | 16 | the same 16 games with and without | |
| strength suite | 1006 positions | 815: the new position (814 without it), no other change | |

The one pair the baseline won both ways is the logged window: in its
first seating the bot with the change killed the seat at 7, which was
the other chair of its own build, and the aristocrats seat won from
there. A first version also counted a Hellrider that another seat's
Withering Torment was about to destroy, and pumped with Purphoros for a
kill the pings could not make (table A, seed 1013, turn 8); a source the
stack already removes now pings nothing.
