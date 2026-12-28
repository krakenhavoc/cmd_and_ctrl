# "Each opponent loses N" takes 2N from a team's one life (#9573, S75)

2026-12-28 UTC, develop at `37a4ec6394`. Two switches, both in
`heuristic/team_each_loss.go`, on in `DefaultConfig` and off in `BaselineConfig`:

- `Config.TeamEachLoss`: what the bot's own each-opponent life loss and damage
  take from the other team.
- `Config.TeamEachLossAtUs`: what the opponents' take from the bot's team.

A Two-Headed Giant team has one life total, and an each-opponent drain takes N
from it for each of its players. The bot compared N with the total once for each
seat. So it missed kills, and where it did see one it counted two.

With the switches on:

- The drain counts once for each player of the team still in the game. A player
  whose life can't change doesn't count, and neither does one who takes no
  damage when it is damage.
- A target drain, or a hit aimed at one of them, comes off the same total once,
  whichever of the two it is aimed at.
- A dead team is one kill, and damage past its life is worth nothing.

Nothing changes where life isn't shared. A test pins a free-for-all, an Emperor
and an Archenemy table.

## The issue's windows

Replayed with the base build or with both switches off, then decided again from
the recorded prompt. The first, second and fourth are fixtures
(`TestATeamsLifeDrainWindows`).

| window | switches off | switches on |
|---|---|---|
| 9530030 game 2, turn 9, other team on 8, after Demonic Tutor | Wurmcoil Engine (+9.51) | Exsanguinate for X=4, a lethal line |
| the same game, turn 11, other team on 10 | Butcher of Malakir (+12.93) | Exsanguinate for X=8, a lethal line |
| 9530041, turn 7, other team on 9 | Austere Command (+20.09) | its land, then the Exsanguinate line |
| 9520041, turn 6, other team on 4 | Arvinox (+11.54) | Gray Merchant for 2, a lethal line |
| 9530001, turn 6, other team on 19 | Living Death (+40.77), "drain 13" | the same cast (+63.67), "drain 26 for lethal" |

On turn 9 of the first game the bot plays its land first, and before the Tutor it
could cast X=5. That Living Death also sacrifices its own payoff, which is a
separate fault and is not touched.

## The runs

| run | result |
|---|---|
| strength suite (2965 positions), base | 2776 |
| the same, switches on | 2776, the same misses |
| the same, both switches off | 2776 |
| head to head, 2HG, `heuristic` x2 against `heuristic-without:TeamEachLoss+TeamEachLossAtUs` x2 | **24 / 48, 50.0% (36.4-63.6%)**, 0 stalls |

The suite is free-for-all, so it can only show that nothing moved there.

The games, `--rotate --lockstep --block-grace 0 --turn-budget 40`:

| table | seeds | switches on, first team | switches on, second team |
|---|---|---|---|
| mono-black-aristocrats + atraxa-superfriends against golgari-reanimator + group-hug | 9573000-011 | 10 / 12 | 2 / 12 |
| mono-black-aristocrats + orzhov-aristocrats against simic-ramp + esper-control | 9573100-111 | 5 / 12 | 7 / 12 |

Only the seats were swapped between the two runs, not the decks, so each policy
played both pairs of decks on every seed. The same pair of decks won all 24 seeds
in both runs, which makes the total 24 of 48. The winning pair finished a turn
sooner with the switches on in 6 seeds, a turn later in 1, and on the same turn
in 17.

**What the games can't show.** They check for a regression, and there is no sign
of one. They show no gain, and the interval is wide. The two switches were not
played apart, and `TeamEachLossAtUs` has no recorded window: its sites were found
by reading the code and are pinned by unit tests only.

Cards came from a dump of the built-in decks' cards, fetched from the Scryfall
API. The arena's `games.jsonl` names both policies `heuristic`, so the wins are
from its Two-Headed Giant table. The tally rows name `37a4ec6394` because the
games were played before the change was committed.

## Not covered

- An each-opponent *trigger or activated ability* already on the stack, such as
  Gray Merchant's, is still not read as a threat to the bot's life, at any table.
- "Each player loses" and the one-card reach of `one_draw_lethal.go` are as they were.
