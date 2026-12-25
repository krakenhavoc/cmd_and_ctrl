# The bar a move has to clear

A cast is priced as what the card is worth once it resolves, less
`Weights.Hand` (1.20) for the card leaving the hand (`valueOfCast`,
`resolvedValue`). The bot takes the best move that scores above its bar:

| Where | Bar |
|---|---|
| Its own main phase, empty stack | `PassThreshold`, 0.25 |
| Anywhere else | `InstantThreshold`, 1.50: holding an instant is a real option |
| One of the two leftover windows (below), for a move that costs only mana and taps | `LeftoverThreshold`, 0.00 |
| Any window, for a move whose only non-mana cost is sacrificing permanents that are dying anyway | `LeftoverThreshold`, 0.00 |
| Any window, for a row that spends counters from its own source while that source is dying anyway, at nothing of the bot's own (#6682) | `DoomedCounterBar`, −1.00 |
| Any window, for a row whose only costs are mana and tapping its own source while that source is dying anyway (#7303, `DoomedTapRows`) | `LeftoverThreshold`, 0.00 |
