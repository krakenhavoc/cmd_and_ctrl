# The bot's own death tokens at full worth (#7850, S75)

`Config.BlockOwnDeathTokensFull` (`block_own_death.go`; off =
`heuristic-without:BlockOwnDeathTokensFull`). The rule: the creature tokens
a death leaves its controller are counted at their full worth on both sides
of a block. `deathPayback` already counted an attacker's that way;
`TokenLossShare` still prices a token the bot loses. A blocker whose death
pays for all of it stays among the block's losses (`freeLossFloor`), so a
clamp on it still draws.

| measurement | result |
|---|---|
| strength suite | 2383 → 2384 / 2754 (pin 821). `judged-3b87c178-1365-s2` gained, none lost; `judged-02de36a7-1645-s1` still passes |
| head to head, switch on vs off, two seats each, rotated, seeds 7850000–7850011, turn budget 40 | 24 / 48, 50.0% (36.4–63.6), pairs 0 same / 24 split, 0 stalls |
| tables | `boros-voltron, mono-green-stompy, mardu-vampires, mono-black-aristocrats` 12 / 24; `selesnya-tokens, golgari-reanimator, mono-red-aggro, esper-control` 12 / 24 |
| `boteval strength --seeds 4` vs the pin (curated) | 19 / 24 (79.2%, 59.5–90.8), Elo +232, pairs 8 / 1 same, 3 split; all 24 games identical to develop `d4cf00a8f` |

No difference is detectable in games: every pair split with the seat, so
the switch rarely changes a board. The case for it is the judged position
and the unit tests (`TestWurmcoilTradesWithSunTitanForItsWurms`, which also
keeps a one-1/1 row and a Rat with no doubler from trading).
