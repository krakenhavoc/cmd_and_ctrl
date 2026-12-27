# #8337: a planar die priced by the plane's chaos

`Config.PriceChaosRows` (`chaos_price.go`) against
`heuristic-without:PriceChaosRows`, bot161, develop `c34b051fa` (roll-up 107)
plus the branch, 2026-12-26 UTC. The entry is
[docs/bot/8337-…](../bot/8337-a-planar-die-priced-by-the-planes-chaos.md).

All runs: `boteval arena --planechase --oracle-text`, lockstep, rotation,
`--block-grace 0`, turn budget 40, `GOMAXPROCS=1`, the `work/s82-cards` dump with
its 35 `reversible_card` printings flattened. Each deal was played twice, two
chairs of each policy, with the chairs swapped (`heuristic,heuristic-without:…,…`
and the reverse).

| measure | result |
|---|---|
| head to head on #8328's three Planechase precon tables: `lcc-veloci-ramp-tor, mkc-revenant-recon, m3c-tricky-terrain, otc-quick-draw` (seeds 3371000–011), `lcc-explorers-of-the-deep, blc-squirreled-away, m3c-eldrazi-incursion, mkc-deep-clue-sea` (3371100–111), `otc-grand-larceny, blc-family-matters, mkc-deadly-disguise, m3c-creative-energy` (3371200–211) | switch on 37 of 72 decided, **51.4% (40.1–62.6%)**; 0 draws, 0 games unfinished; deals won by the same policy in both seatings: on 3, off 2, split 31 |
| `boteval strength --seeds 4` against the pin `7f9090ce8b6f` (curated, no Planechase, so the switch never fires) | 15 of 24 (62.5%, 42.7–78.8%), Elo +89, pairs 5 (4 / 1) / 7 split, 0 stalls: **identical game by game** to develop `c34b051fa` |
| strength suite | 2700 / 2906 on both (pin 892), 0 new misses |

The head to head is noise, as expected: a harmful chaos is one roll in six under
the few planes whose chaos rows declare a sweep or discard the hand. The switch is
kept because it removes clearly wrong decisions, in `chaos_price_test.go`:

- under Academy at Tolaria West with four cards in hand, the free roll (a sixth of
  a four-card discard, −0.80, against the flat +1.00) is skipped; with an empty
  hand or one card it is still taken;
- under Astral Arena with only the bot's three 2/2s out, the free roll is
  skipped; with only an opponent's out, it is taken, and so is #8328's paid roll
  with spare mana, which its fixed sweep gate refused;
- a chaos that costs the bot is the roll `PriceDiceIgnore` ignores.

`plane_chaos_row_test.go` holds the wire mark: Academy's and Astral Arena's chaos
rows carry `chaos`, and their other rows don't.

## bot240: The Pit's chaos edict (`Config.PriceChaosEdicts`)

`Config.PriceChaosEdicts` (`chaos_edict.go`) against
`heuristic-without:PriceChaosEdicts`, bot240, develop `f4e4bc1b9` plus the
branch, 2026-12-27 UTC, with the same settings, tables and seeds as above.

| measure | result |
|---|---|
| head to head on the same three Planechase precon tables (seeds 3371000–011, 3371100–111, 3371200–211), both seatings | switch on 36 of 72 decided, **50.0% (38.7–61.3%)**; 0 draws, 0 unfinished; deals won by the same policy in both seatings: on 0, off 0, split 36 |
| `boteval strength --seeds 4` against the pin `7f9090ce8b6f` (curated, no Planechase, so the switch never fires) | 14 of 24 (58.3%, 38.8–75.5%), Elo +58: the same as develop `f4e4bc1b9` |
| strength suite | 2764 / 2958, as on develop, 0 new misses |

Every deal went to the same chair in both seatings, so the switch decided no
game. A chaos is one roll in six, and only under The Pit. The switch is kept
because it removes a clearly wrong decision (`chaos_edict_test.go`): with only
the bot's two 6/6s on the table, the free roll under The Pit is skipped. With
an artifact creature only, with an opponent's creature only, or with one
creature each, the roll is still taken. `TestThePitChaosRowIsAnEdict` pins the
real row's label and purpose.
