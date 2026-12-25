# No chump under a shield already up (#7728, S75)

`block_fog.go` reads a Fog still in hand. A shield already up was only
the banner's label (`damage_shields: ["Selfless Squire"]`), with no
protected player or scope, so at 9 life facing 20 the bot chumped Titania
with the Selfless Squire whose own enters trigger had already prevented
all damage to it this turn, and would have grown the Squire by 20
(`judged-e1855174-1447-s3`).

The view now carries `player_shields` (additive, `GameView.PlayerShields`,
`game.PlayerDamageShields`): one entry per live shield that prevents all
damage, or all combat damage, that would be dealt to a player this turn
from any source, with the protected player's id ("" for every player, a
cast Fog). A shield against one source, a charged one or one on
permanents only is not listed.

`Config.BlockReadsPlayerShields` (on, `block_player_shield.go`): with one
on the bot or on every player, and no "damage can't be prevented" effect
live, no attacker connects. A block saves no life, poison, commander
damage or crown, and is priced only for what it kills and loses.
`heuristic-without:BlockReadsPlayerShields` seats today's heuristic
without it; `BaselineConfig()` turns it off.
[Measurement](../bot-measurements/7728-block-reads-player-shields.md).
