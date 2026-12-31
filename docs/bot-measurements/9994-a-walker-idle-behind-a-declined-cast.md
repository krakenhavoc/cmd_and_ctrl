# A walker idle behind a declined cast: part 1's strength position (#9994, S75)

bot394, round 12. Branch `feat/bot-r12-bot394-2`, on develop `0d3a5a3fd`
(roll-up 209). The fix is bot311's `Config.LootSkipsDeclinedCasts`
(`loot_declined_cast.go`, roll-up 159); this adds the window from a real game
that the done-when asked for. bot372 looked for one on `3c248f5fd` and found
none that replayed cleanly.

## The window

Wide table, `--decks jund-landfall,atraxa-superfriends,group-hug,dimir-ninjas
--rotate --lockstep --block-grace 0 --oracle-text --turn-budget 40`, every seat
`heuristic-without:LootSkipsDeclinedCasts`, `--seed 39410100`, game 1 (seed
39410100). Seat 0 (jund-landfall), round 9, seq 1845, postcombat main.

Lord Windgrace is on 7 loyalty, with Three Visits alone in hand and about twenty
lands out. With the switch off, the +2 ("discard a card, then draw a card")
prices **+0.00**, level with passing: Three Visits counts as "a card it can cast
first", although its cast prices −0.37 and is declined. The seat passed at seqs
1814 and 1845, and Windgrace stayed on 7 for the turn. With the switch on, the
+2 prices **+1.40** in every window of that turn (seqs 1804, 1814, 1845).

Strength position `loyalty-plus-declined-cast-f3ac7758-1845-s0` (`choice`,
`loyalty`): the +2 is accepted, and passing is rejected.
`TestAWalkerIsNotLeftIdleBehindADeclinedCastPosition9994` pins it: switch on
takes the +2, switch off doesn't. It passes with `-count=20`.

## Measurements

`boteval strength --no-games` on the branch:

| current | suite agree | `choice` | new misses |
|---|---:|---:|---:|
| `heuristic` | 2909 / 3094 | 91 / 91 | 0 |
| `heuristic-without:LootSkipsDeclinedCasts` | 2908 / 3094 | 90 / 91 | 1 (this position) |

The pin (`heuristic-pinned`) takes the +2 here as well, so it's not a gain
against the pin. It is a regression guard for the switch. No code changed, so
there's no head to head to run.

A scan of the 21 windows in game 1 where a plus ability was on offer found this
turn's windows to be the only ones where the switch changes the pick.
