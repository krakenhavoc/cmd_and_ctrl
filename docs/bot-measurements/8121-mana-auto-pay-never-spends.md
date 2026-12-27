# Mana auto-pay never spends is no mana to the bot (#8121, S75)

`Config.DropOpaqueRiderMana` (`heuristic/opaque_rider_mana.go`; the switch is in
`config_mana.go`; off = `heuristic-without:DropOpaqueRiderMana`). On in
`DefaultConfig`, off in `BaselineConfig`. What it does is in
[bot/8121-mana-auto-pay-never-spends.md](../bot/8121-mana-auto-pay-never-spends.md).

| run | result |
|---|---|
| five lands, Hourglass of the Lost and Aethersphere Harvester in hand, switch off | plans both, casts the Hourglass, strands the Harvester |
| the same, switch on | no plan holds both; casts the Harvester |
| `boteval strength --no-games`, switch on | 2764 / 2958, no new misses |
| the same, switch off, and the base without the change | 2764 / 2958, identical reports |
| `strength --no-suite`, the `otc` and `m3c` precon tables, seeds 8121000, 8121010, 8121020 and 8121030, `--seeds 3` each, on against off | 24 / 48, 50.0% (95% CI 36.4%–63.6%); all 24 deals split |

The first two rows are `aiseat/opaque_rider_mana_test.go`, through the real view,
enumerator and auto-tapper. It is a smaller board than seed 10010503's, which was
not replayed.

**What these can't show.** The suite's positions are frozen views from before
`auto_tap_skips` existed, so the switch reads nothing in them. The two tables were
chosen because four of their eight decks hold Hourglass of the Lost or Glittering
Stockpile, one card each; every deal split, so the games show no difference and
could not show a small one. The reason to keep it is that the plan now counts the
mana the engine will spend. The card dump held only the built-in decks' cards,
fetched from Scryfall's API, not the full bulk file.

**Which rows are marked.** 209 rows of today's catalog. Most are costs the bot's
mana model already left out (a sacrifice of another permanent, a discard, an
exert). 57 are plain {T} rows it could have counted: 48 for a rider the
auto-tapper can't read, and nine for their output or cost, such as Spectral
Searchlight, Victory Chimes, Rosheen, Roaring Prophet and Jegantha, the Wellspring.
Gemstone Mine, which the issue names, is no longer one: its rider now declares what
it does, and the auto-tapper plans it (#8134). Neither is Abyssal Lotus (#8839),
whose "{T}, Exile this artifact" it plans.
