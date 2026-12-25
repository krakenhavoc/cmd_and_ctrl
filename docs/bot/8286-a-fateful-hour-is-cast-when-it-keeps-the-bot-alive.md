# A fateful hour is cast when it keeps the bot alive (#8286)

`Config.FatefulHourSaves` (`fateful_hour.go`; off =
`heuristic-without:FatefulHourSaves`). Courageous Resolve's fateful hour ("If
you have 5 or less life, you can't lose life this turn, you can't lose the game
this turn, and your opponents can't win the game this turn") is declared as
`Purpose.CantLoseAtLife` (5). Before it, the spell was priced as its draw and its
protection grant, and at 1 life the bot passed it and died to a Walking Ballista
ping (data95, seed 9595602).

On an opponent's turn at that life or less, the cast is worth `shieldLethalSave`
when an opponent can still make the bot lose that life this turn: lethal combat
damage once blockers are declared, a loss aimed at the bot on the stack
(`stackLossAtMe`, plus an activation whose source has left the battlefield, read
off its `ability_rows`), or the opponents' ping rows that can be activated now
(counters, a tap, or once for a mana-paid row). The card draws, so no card is
charged, and the end-step draw hold doesn't delay it. With no such threat, on
the bot's own turn, or above the life it names, the spell keeps its ordinary
price.

Measured in [8286](../bot-measurements/8286-a-fateful-hour-is-cast-when-it-keeps-the-bot-alive.md).
