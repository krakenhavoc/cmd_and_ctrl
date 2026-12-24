# Steel Overseer's free tap and a haste equip onto a fresh attacker (#7150, S75)

Two of #7150's judged windows, free value passed over. In
`judged-13db76d1-3546-s3` Steel Overseer stayed untapped at an opponent's end
step with the bot's turn next, beside a dozen artifact creatures. #7120's
free-tap price read only "each other creature you control", so the row kept
the flat activation price under the bar. `Config.FreeArtifactTeamCounters`
(`free_activation.go`) gives "each artifact creature you control" the same
price, its source included. In `judged-c442010a-1551-s2` Lightning Greaves'
equip {0} stayed on Ureni (cast on an earlier turn, so it attacks without
them) while the summoning-sick Teval sat out. `equip_move.go` compared the two
bodies only. `Config.EquipHasteToFresh` (`equip_haste.go`) prices a haste
Equipment's equip onto a summoning-sick creature of the bot's own, in its
precombat main phase, by the attack the creature then makes
(`attackGivenUp`). A host that entered this turn needs the haste and keeps
it. Both windows pass and leave `known-misses.txt`.
`heuristic-idlefreevalue` seats both switches off.

Measured on `feat/bot-r11-judged21-1` (`6432c0e52`, which carries
`feat/bot-r11-judged20-1`, on develop `a27a19a08`) plus this change, decks
from the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened, lockstep, rotation, turn budget 60, Wilson 95% intervals:

| run | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-idlefreevalue`, the curated tables (Steel Overseer and Swiftfoot Boots in mono-blue-artifacts; Greaves and Boots in mono-white-weenie) | 180000–180007 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0; every deal split |
| `boteval strength --seeds 8`, against the pin | 180100–180107 | 48 | 30 / 18, 62.5% (48.4–74.8), Elo +89; pairs 7 / 1 / 16 |
| the same, on the base | 180100–180107 | 48 | 31 / 17, 64.6%; 47 of 48 games the same winner on the same turn |
| against the pin, table C alone, branch and base | 180200–180215 | 32 | 22 / 10 on both, 68.8% (51.4–82.0); every game the same winner |

The one game that changed against the base (C 180102, swapped) had the
current side holding izzet-spellslinger and gruul-counters, neither of which
holds Steel Overseer or a haste Equipment, so it is run-to-run variance, not
the change. Strength suite: 1180 of 1371 against the base's 1178, the pin
516 on both, no new miss. The games can't tell the two apart; the change is
kept for the two decisions it fixes.
