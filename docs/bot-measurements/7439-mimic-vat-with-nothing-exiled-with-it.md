# Mimic Vat with nothing exiled with it (#7439, S75)

`Config.RefuseEmptyCopyRows` (`empty_copy_rows.go`; off = `heuristic-copyemptyvat`). judged42's `judged-ea036c30-2047-s1` (seed 7481707, lcc-veloci-ramp-tor) paid {3} for Mimic Vat's token with no card exiled with the Vat. A row of the bot's own that copies "a card exiled with this", one exiled with its own name or "the exiled card", and whose cost exiles nothing, is now priced below the pass while no exiled card's `exiled_with` names its source. `TestMimicVatWithNothingExiledIsNotActivated` fails with the switch off. Measured on develop `70ecc233c` (roll-up 47) plus the change, lockstep, rotation, `BlockGrace` off, turn budget 60, decks from the `work/s82-cards` dump with its 35 `reversible_card` printings flattened.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-copyemptyvat`, the LCC table (lcc-blood-rites, lcc-explorers-of-the-deep, lcc-ahoy-mateys, lcc-veloci-ramp-tor: each runs Mimic Vat) | 743900–743931 | 64 | 33 / 31, 51.6% (39.6–63.4), Elo +11; pairs 1 / 0 / 31 split; 0 stalls |
| `boteval strength --tables precon --seeds 4` against the pin, develop then the branch | 743000–743003 | 48 | 24 / 24 both, 50.0% (36.4–63.6), Elo +0, pairs 5 / 5 / 14; all 48 games the same winner on the same turn |
| strength suite | | 2199 positions | 1836 on both, the pin 687, no new miss |

The games cannot tell it from noise. It is kept because it removes a clearly wrong decision with no regression in the suite or the games.
