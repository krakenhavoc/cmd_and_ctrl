# A flicker costs the Equipment it drops (#8372, bot147)

bot147 (#3615, round 11 A) measured `Config.FlickerChargesEquipment` and
Sword of Hearth and Home's `FlickersTarget(0)` on develop `f517d34bb`
(roll-up 102). Every run is lockstep with rotation, turn budget 60,
`--block-grace 0`, on the `work/s82-cards` dump with its 35
`reversible_card` printings flattened. See
[`../bot/8372-a-flicker-costs-the-equipment-it-drops.md`](../bot/8372-a-flicker-costs-the-equipment-it-drops.md).

| measurement | result |
|---|---|
| the audit's 24 games, four `heuristic` seats, `--autopass --oracle-text`: A `mardu-vampires, lcc-explorers-of-the-deep, boros-voltron, wubrg-dragons` (1470000–007), B `lcc-blood-rites, blc-squirreled-away, boros-voltron, lcc-ahoy-mateys` (1471000–007), C `boros-voltron, mono-white-weenie, lcc-veloci-ramp-tor, mardu-vampires` (1472000–007), develop vs the branch | Sword of Hearth and Home triggered 8 times on both. Develop picked the bot's own equipped creature or a token 7 times and declined 0; the branch picked one 0 times and declined 3, and flickered an unequipped creature the other 5 (Knight of the White Orchid twice, Thalia, Archangel of Thune, a bare Aurelia). The same deck won all 24 games; 1472006 ended a turn sooner (T11 → T10, boros-voltron) |
| head to head, `boteval strength --current heuristic --baseline heuristic-without:FlickerChargesEquipment`, three boros-voltron tables (with `mono-white-weenie, lcc-veloci-ramp-tor, mardu-vampires`; `lcc-blood-rites, blc-squirreled-away, lcc-ahoy-mateys`; `mono-green-stompy, wubrg-dragons, lcc-explorers-of-the-deep`), seeds 1473000–007, both seatings, 48 games | 24 / 48, 50.0% (36.4–63.6%), Elo +0, deal pairs 0 / 0 / 24 split, 0 stalls; boros-voltron won 11 of 24 held by each side |
| `boteval strength --seeds 8` against the pin `7f9090ce8b6f`, seeds 1474000–007, 48 games | branch 35 / 47 decided, 74.5% (60.5–84.7%), Elo +186, pairs 11 / 0 / 12 (1 with a stall draw); develop on the same deals the same. 47 of 48 games have the same winner on the same turn; the other (table 1, 1474006) is boros-voltron's win on T10 instead of T11 |
| strength suite | 2688 / 2893 on both (pinned 890), 0 new misses |

The Sword is in one deck (boros-voltron), and its trigger needs the
equipped creature to connect, so the head to head can't separate the
policies; the fix is kept because it removes a clearly wrong decision (the
voltron deck stripping its own threat) with no game or suite regression.
