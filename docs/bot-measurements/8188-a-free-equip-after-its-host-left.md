# A free equip is made again once its host has left (#8188)

`Config.FreeEquipAfterHostLeaves` (`free_repeat.go`; off =
`heuristic-without:FreeEquipAfterHostLeaves`). #2777 prices a free
activation the bot already made this turn below passing, and Lightning
Greaves' Equip {0} is one. The policy now remembers which creature it last
equipped with each free equip row this turn. Once that creature has left the
battlefield and the Equipment is on none of the bot's creatures, the next
equip is a new activation, not a repeat. While the creature stays, the cap
holds, so an equip that didn't attach can't loop.

## The windows (bot114 audit, develop `7a1829317`, roll-up 88)

48 all-heuristic four-seat games: lockstep, rotation, `--block-grace 0`, turn
budget 40, `GOMAXPROCS=1`, decision log `all`, and the `work/s82-cards` dump
with its 35 `reversible_card` printings flattened and its art-series rows
dropped.

| table | seeds |
|---|---|
| T0 `boros-voltron, blc-animated-army, mono-white-weenie, otc-most-wanted` | 11400000–011 |
| T1 `boros-voltron, otc-quick-draw, selesnya-tokens, mkc-blame-game` | 11400100–111 |
| T2 `blc-animated-army, mono-white-weenie, mono-green-stompy, atraxa-superfriends` | 11400200–211 |
| T3 `boros-voltron, mono-white-weenie, dsc-endless-punishment, mardu-vampires` | 11400300–311 |

In 6 turns, Lightning Greaves fell off a creature that left the battlefield
and the equip onto another was priced at −1.00 ("free activation already made
this turn"). 4 of those were Adeline, Resplendent Cathar dying in combat
(11400304 turn 8 with Lyra Dawnbringer beside her, 11400202, 11400000,
11400305). The other 2 were precombat (11400304 turn 6, 11400306 turn 7).

Unit board: `TestFreeEquipIsMadeAgainOnceItsHostHasLeft` (fails with the
switch off) and the guard `TestFreeEquipStaysCappedWhileItsHostRemains`.

## Measured

| run | games | result |
|---|---:|---|
| head to head: two `heuristic` vs two `heuristic-without:FreeEquipAfterHostLeaves`, T0–T3, seeds 11410000–007, both seatings | 64 | 32 / 64, 50.0% (Wilson 95% 38.1–61.9); same policy won both seatings 0 / 0, split 32 |
| replay of the 48 audit games on the branch | 48 | 0 windows price a loose free equip as a repeat (6 turns before); all 48 games have the same winner |
| `boteval strength --seeds 4` (curated) against the pin `7f9090ce8b6f` | 24 | identical to develop game for game: 16 / 24, 66.7% (46.7–82.0), Elo +120, pairs 6 (5 / 1) / 6 split, 0 stalls |
| strength suite | 2848 | 2630 pass on both develop and the branch, 218 known misses, 0 new |

**Verdict:** kept. The games can't show it: the switch fires about once in
eight games, and the shroud it restores matters only when an opponent then
aims removal at the creature. It removes a clearly wrong pass with no
regression.
