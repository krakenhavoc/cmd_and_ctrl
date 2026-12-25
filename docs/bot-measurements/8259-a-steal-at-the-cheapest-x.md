# A steal at the cheapest X (#8259, S75)

`Config.StealAtCheapestX` (`enter_steal_x.go`; off is
`heuristic-without:StealAtCheapestX`). Thieving Skydiver kicked was offered at one
X, the most the mana paid. The bot is now offered each X that takes something
better, takes the same permanent for the least X, and can plan the kicked cast
beside another spell
([entry](../bot/8259-a-steal-bounded-by-x-is-cast-for-the-x-it-needs.md)).

## The issue's positions

| position | result |
|---|---|
| Sol Ring to take, 6 Islands, a three-drop in hand (real game, `steal_x_game_test.go`) | on: Ring at X=1 and the three-drop; off: not both |
| `judged-6bcbd4d5-803-s1` with the steal declared and the X values a live window offers | X=4 for Thran Dynamo, as judged. With the Dynamo removed: X=2 for Thought Vessel, then Ghostly Pilferer; before, the Skydiver unkicked |
| `judged-6bcbd4d5-803-s1` as frozen | still a known miss: its view is older than `enters_steals` |
| bot59's game (seed 5959007) | not replayed: `otc-desert-bloom` does not load from the card dump used here (Heaven // Earth resolves to another oracle ID) |

## Strength suite

2,644 of 2,856 with the switch on and with it off, no new miss, and the same 212
known misses. No position's choice changes: only one offers a kicked Skydiver.

## Games

All-heuristic tables of `otc-most-wanted`, `otc-grand-larceny`, `otc-quick-draw` and
`mkc-deadly-disguise` (the second and third hold the Skydiver), seeds
8259000–8259047, `--rotate --lockstep --block-grace 0 --turn-budget 40
--oracle-text`, two seats with the switch on and two with it off. The rule, set
before the first game: drop it if a changed decision is a clear mistake no fix
removes, or if the on side's 95% interval lies wholly below 50%.

| run | games | on side wins | Wilson 95% |
|---|---:|---:|---|
| first run, on with `otc-most-wanted` and `otc-quick-draw` (before the fix below) | 48 | 31 | 50.4–76.6% |
| the same, after the fix | 48 | 31 | 50.4–76.6% |
| the same seeds, policies swapped, after the fix | 48 | 15 | 19.9–45.3% |
| **the last two pooled** | **96** | **46 (47.9%)** | **38.2–57.8%** |

`--rotate` moves a deck together with its policy, so one run alone compares the
decks: `otc-most-wanted` wins half the games on either side. The swapped run was
added for that after the first run was read. Pooled, the two decks that hold the
Skydiver won 14 of 96 with the switch on and 15 of 96 with it off. 36 of the 48
seeds had the same winning deck and length in both runs.

Every logged window with a kicked Skydiver on offer, on either side, was decided
again with the switch on and off.

| run | windows | choice changes |
|---|---:|---:|
| after the fix | 70 | 20 |
| after the fix, policies swapped | 76 | 22 |

Most windows are in both runs: 21 different ones change. They take the same
permanent for less, steal beside a spell the bot used to pair with an unkicked
Skydiver, or cast a mana rock first and then steal. Read one by one, none is a clear
mistake. Over both runs the on side kicked 23 of the 25 Skydivers it cast with the
kicker on offer, the off side 15 of 26. The engine refused no move.

The first run showed one bug, since fixed. The charge for unused X made the rule
that plays a land before an X spell (`landBeforeX`) think a bigger X was worse, so
the bot cast the Skydiver before its land drop (seeds 8259015 and 8259042).

## Why it is kept

It acts, it fixes the issue's positions, and it shows no harm. The games show no
gain: 96 of them could not separate a card that is one of a hundred, in two of four
decks, from no change. They also say nothing about other cards, since the Skydiver
is the only one that declares a steal bounded by X.
