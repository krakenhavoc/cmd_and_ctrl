# No chump under a shield already up (#7728, S75)

**Change.** The view gains `player_shields` (additive,
`GameView.PlayerShields` from `game.PlayerDamageShields`): one entry per
live shield that prevents all damage, or all combat damage, that would be
dealt to a player this turn from any source, with the protected player's
id ("" for every player, a cast Fog) and `combat_only`. A shield against
one source, a charged one, or one on permanents only is left out.
`Config.BlockReadsPlayerShields` (`block_player_shield.go`) reads it in
`decideBlock`: with one on the bot or on every player, and no "damage
can't be prevented" effect live, nothing connects, so a block saves no
life, poison, commander damage or crown and is priced only for what it
kills and loses. Off: `heuristic-without:BlockReadsPlayerShields` and
`BaselineConfig`.

**The window.** `judged-e1855174-1447-s3`: at 9 life facing 20, the bot
blocked Titania with Selfless Squire (+41.31), whose own enters trigger
already prevented all damage to it this turn. The view carried only
`damage_shields: ["Selfless Squire"]`. The position's frozen view is
stamped with the field the server now sends,
`player_shields: [{"player": <the bot>}]` (one key added, nothing else
changed), and it passes.

All runs: four seats, lockstep, rotated, both seatings of every deal,
turn budget 60, `GOMAXPROCS=4`, decks from the `work/s82-cards` dump with
its 35 `reversible_card` printings flattened. Wilson 95% intervals over
decided games. The head to heads ran on develop `49d9f4dbb`; the pin run and the suite are on `d48e9d78a`, which the branch was rebased on.

| run | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-without:BlockReadsPlayerShields`, curated tables | 7728000–7728007 | 48 | 24 / 48, 50.0% (36.4–63.6), Elo +0; pairs 0 / 0 / 24 split |
| head to head, the six precon tables | 7728100–7728103 | 48 | 24 / 48, 50.0% (36.4–63.6), Elo +0; pairs 0 / 0 / 24 split |
| `boteval strength --seeds 8` against the pin (curated), develop `d48e9d78a` vs the branch | 1000–1007 | 48 | identical: 32 / 48, 66.7% (52.5–78.3), Elo +120, pairs 11 / 3 / 10, every game the same winner on the same turn |

**Strength suite:** 2266 / 2692 on the branch against develop `d48e9d78a`'s 2265 (pin 805): `judged-e1855174-1447-s3` leaves known-misses, no new miss.

**Tests.** `cards/effects/tests/p/player_shields_view_test.go`: Selfless
Squire's shield is listed on its controller, a Fog on one player and a
plain Fog (every player) as combat only, and a one-source shield and a
creatures-only shield are not listed though both are on the banner.
`block_player_shield_internal_test.go`: the window passes and chumps with
the switch off; the guards (the shield on another player, no whole
shield, "damage can't be prevented") still chump at 9 facing 20, and a
Fog already cast covers the bot.

**Kept** because it removes a clearly wrong block with no regression in
the games or the suite. Every deal split the same way in both seatings:
the games cannot show an effect.

## Rebuilt on develop `8c583e70d` (bot92, 2026-12-25)

bot44's branch was RETURNED on #6980: `ws/e2e_test.go`'s
`TestNormalizeViewCarriesEveryTopLevelField` needs every top-level GameView
field set and normalised. The rebuild maps `player_shields[].player` through
the normaliser, sets one in its every-field fixture, adds `player_shields?` to
the GameView summary in `docs/protocol.md`, removes the position's file from
`known-misses/` (one file per position since #7514), and keeps the
pair-block guard on #7729's new `pairBlockValue` signature.

Curated tables, `work/s82-cards` dump with its 35 `reversible_card` printings
flattened, both seatings of every deal:

| run | seeds | games | result |
|---|---|---:|---|
| `boteval strength --seeds 4 --current heuristic --baseline heuristic-without:BlockReadsPlayerShields` | 1000–1003 | 24 | 12 / 24, 50.0% (31.4–68.6), Elo +0; pairs 0 / 0 / 12 split |
| `boteval strength --seeds 4` against the pin, develop `8c583e70d` vs the branch | 1000–1003 | 24 | identical: 16 / 24, 66.7% (46.7–82.0), Elo +120, pairs 5 / 1 / 6, every game the same winner on the same turn |

**Strength suite:** 2603 / 2820 on the branch against develop's 2602:
`judged-e1855174-1447-s3` passes and leaves known-misses (217 left), no new
miss.
