# What a computed mana row makes (#7249, S75)

The Tron lands' mana row is computed (a `ProducedFunc`), so the view sent
no `produced` and the heuristic guessed one colourless mana for each
piece. Two judged windows took a land that completes nothing:
`judged-888d4a29-2981-s2` (judged23: Sylvan Scrying took Sunken Hollow
beside an Urza's Mine and Power Plant) and `judged-69625d51-1751-s3`
(judged24: Command Tower beside a Tower and a Power Plant). The server now
sends `produces_now` ([protocol.md](../protocol.md)), and
`Config.ReadComputedMana` reads it ([bot.md](../bot.md)). The 48 frozen views
that hold a Tron piece on the battlefield or among a search's options
carry the field, added by script and checked additive (each view less
`produces_now` equals the old one).

Runs: develop `4c0cc390d` (roll-up 33) plus the queued
`feat/bot-r11-lands8-1`/`-2`, `-judged23-1` and `-judged24-1`, then the
change. Decks come from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened. All runs are lockstep with
rotation, both seatings of every deal, turn budget 60.

| run | tables | seeds | games | result | deal pairs (on / off / split) |
|---|---|---|---:|---|---|
| head to head, `heuristic` vs `heuristic-computedmanablind` | M3C (all four decks hold Tron pieces or other computed lands) | 249000–249023 | 48 | 23 / 25, 47.9% (34.5–61.7), Elo −14 | 1 / 2 / 21 |
| `heuristic` vs the pin | precon | 249600–249603 | 48 | 30 / 18, 62.5% (48.4–74.8), Elo +89 | |
| `heuristic-computedmanablind` vs the pin, same deals | precon | 249600–249603 | 48 | 30 / 18; the same winner in all 48 games, 45 identical | |
| strength suite | | | 1,638 positions | 1,368 against the base's 1,366 (pin 563): the two Tron windows pass, no other position changes | |

The games don't tell the change apart from noise. It is kept for the two
decisions it fixes and the wire field it adds.
