# A land drop that decks the bot (#6696, S75)

Round 9's judged window `judged-9685ef5d-1999-s2`: with two cards left
in its library, Tatyova, Benthic Druid (landfall: draw) and Icetill
Explorer (landfall: mill) on its board, the bot played Reflecting Pool
from its graveyard at the flat `LandValue` (+8.00). The draw and the mill
take the last two cards, and its next draw loses it the game. Icetill
Explorer now declares its mill (`landfall_payoff.mills`), and with
`Config.LandfallKeepsLibrary` a land drop whose declared landfall draws
and mills reach the cards left in the library is priced as a loss
(bot.md [The library is a clock](../bot.md#the-library-is-a-clock-6790-s75)).
`landfall_library_test.go` pins it: no land at one or two cards, the land
at three, and the land with the switch off.

The judged position stays a known miss. Its view is frozen without the
mill, and once the land is refused the bot's next pick is Kodama's Reach
(+5.24), whose search takes the last two cards as well. A search that
empties the library is not covered yet.

Measured on develop `11a61a107` plus the change, 2026-12-18 UTC, decks
from the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened, `boteval strength` (lockstep, rotation, every deal in both
seatings), Wilson 95% intervals:

| run | seeds | games | result | deal pairs won both ways (this / other) |
|---|---|---:|---|---|
| head to head against `heuristic-landfalldecks`, curated table A (simic-ramp runs Tatyova) | 1000–1047 | 96 | 47 / 47 (2 draws), 50.0% (40.1–59.9), Elo +0 (−70 to +70) | 0 / 0, 47 split, 1 drawn both ways |
| against the pin, curated tables | 1000–1023 | 144 | 96 / 48, 66.7% (58.6–73.8), Elo +120 (+61 to +180) | 30 / 6, 36 split |
| strength suite | | 1005 positions | 813, the pin 443; no new misses | |

The rule did not fire in the head to head: every deal split or drew the
same way in both seatings. The two draws are both seatings of seed 1014,
which stall at turn 10 with the switch idle, so they are not this change.
It is kept because it removes a decision that loses the game, with no
regression.
