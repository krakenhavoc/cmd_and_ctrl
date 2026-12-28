# A draw punisher is read by every card of the draw step (#9577, S75)

2026-12-28 UTC, develop plus #9556 (`37a4ec6394`). Switch:
`Config.DrawPunishersCountTheStep` (`heuristic/draw_step_loss.go`; off =
`heuristic-without:DrawPunishersCountTheStep`). On in `DefaultConfig`, off in
`BaselineConfig`.

The draws of the coming step are now its own card, plus what the declared
`draw_step_draws` rows on the battlefield add, up to the player's draw limit. A
teammate's are added only where the life total is shared. Both `atPunisherBest` and
`drawPunisherClock` read them. The library clock still raises the bot's own count; the
teammate's library is not tracked. A teammate's punisher that hits only its
opponents no longer counts against the team.

This changes a free-for-all table too: the step's second card is the bot's own there.

## The issue's window

`dsc-death-toll, blc-peace-offering, dsc-endless-punishment, m3c-graveyard-overdrive`,
seed 9520061, turn 7, own upkeep at 4 life, replayed from the decision log. The replay
also sets the bot's library counts on its last two turns (84 and 83), worked back from
the logged windows. A fresh policy has no library clock, and with the switch off it
waits for the main phase instead. With the counts it repeats the game's decision and
both its prices.

| switch | Beast Within goes at |
|---|---|
| off | Demon of Fate's Design (+9.35), moved from Spiteful Visions (+3.14) |
| on | Spiteful Visions (+11.50) |
| on or off, at 20 life | waits for the main phase, for the Demon |

In this window the clock's price decides by itself. A unit test covers the upkeep guard
alone, on a punisher the clock does not count.

The guard still reads one permanent at a time. Two punishers that kill only together
don't hold the answer there.

## Suite and games

The suite is 2776 / 2965 before and after. The games were played with #9576's and
#9575's switches: 24 / 48, no gain claimed
([the table](9576-the-teams-next-turn-is-the-bots.md#games)).
