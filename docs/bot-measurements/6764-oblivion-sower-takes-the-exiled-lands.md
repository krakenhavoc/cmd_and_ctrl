# Oblivion Sower takes the exiled lands (#6764, S75)

judged22's `judged-4edd8c21-588-s0` (m3c-eldrazi-incursion, seed
195609, round 4): Oblivion Sower's cast trigger offered an Island, a
Sunken Hollow and a Swamp from an opponent's exile, to put onto the
battlefield under the bot's control, and the bot chose nothing. The
prompt declared no destination and the exile-put rule read only the
bot's own cards, so the pick had choose_cards' flat price and the
enumerator's first offer won. **The change** is in
[bot.md](../bot.md): the prompt declares the battlefield, and
`Config.PriceForeignExilePuts` lets `exile_put.go` price another
player's card when the question ends "onto the battlefield under your
control". `TestOblivionSowerTakesTheExiledLands` fails with the switch
off; the Sower's engine test checks the declaration.

Measured on develop `6d270a474` (roll-up 31) plus judged22-1's two new
commits, decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened, lockstep, rotation, turn budget 60:

| run | tables | seeds | games | result | deals won both seatings |
|---|---|---|---:|---|---|
| head to head against `heuristic-foreignexileflat` | precon M3C (both Oblivion Sower decks) | 240000–240015 | 32 | 17 / 15, 53.1% (36.4–69.1), Elo +22 | 1 / 0, 15 split |
| `boteval strength --seeds 4` against the pin, with it | curated | 242000–242003 | 24 | 16 / 8, 66.7% (46.7–82.0), Elo +120 | 5 / 1, 6 split |
| the same, without it | curated | 242000–242003 | 24 | 16 / 8, the same 24 games | 5 / 1, 6 split |
| strength suite | | | 1,514 positions | 1293 with it, 1292 without; the pin 538; no new miss | |

The head to head is noise: the Sower is one card in two decks. The
change is kept because it removes a clearly wrong decision (three free
lands declined) with no regression in games or the suite.
