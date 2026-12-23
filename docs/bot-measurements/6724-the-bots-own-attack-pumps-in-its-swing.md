# The bot's own attack pumps in its swing (#6724, S75)

`judged-88b1c169-1161-s3` (round 11, blind): the bot passed its attack
with Goreclaw, Polukranos and a Bristling Hydra against a tapped-out
seat at 10 behind Thalia and a pro-creatures Aurelia. Goreclaw's attack
trigger makes the swing lethal; the bot's own swing never counted it.
`Config.OwnAttackPumps` (bot.md
[The bot's own attack pumps in its swing](../bot.md#the-bots-own-attack-pumps-in-its-swing-6724-s75))
counts it, and the position passes.

Measured on develop `11a61a107` plus the change, 2026-12-18 UTC, decks
from the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened, lockstep, rotation, Wilson 95% intervals, no stalls. Goreclaw
is the one card declaring an attack pump, and it is on curated table B,
so the head to head runs there; on tables A and C the two builds play
the same games.

| run | games | result | deal pairs won both ways |
|---|---:|---|---|
| head to head against `heuristic-noownattackpumps`, table B, seeds 1000–1047 | 96 | 48 / 48, 50.0% (40.2–59.8), Elo +0 | 0 / 0, 48 split |
| against the pin, table B, seeds 1000–1023, with the change | 48 | 33 / 15, 68.8% (54.7–80.1) | 11 / 2 |
| against the pin, table B, seeds 1000–1023, develop | 48 | 33 / 15, 68.8% (54.7–80.1) | 11 / 2 |
| against the pin, curated, seeds 1000–1023, with the change | 144 | 97 / 47, 67.4% (59.3–74.5), Elo +126 | 31 / 6 |
| strength suite | 1005 positions | 814 (develop 813: the judged window; no other change), the pin 443 | |

Against the pin on table B, 6 of 48 games differ from develop's, all in
the seating where the bot holds Goreclaw, and none changes its winner.
In 3 of them the bot's kill comes a turn earlier.
