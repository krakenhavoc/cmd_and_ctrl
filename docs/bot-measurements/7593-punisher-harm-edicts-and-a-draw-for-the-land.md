# Punisher prices, edict rows and a draw for the land (#7593, #7595, #7598, S75)

Three changes measured as one batch: "sacrifice or lose life" cards declare
`life_cost` and `harm` on their options (#7593), triggered edicts declare
`remove` and whom they reach (#7595), and `Config.DrawFindsLandDrop`
(`land_draw.go`, #7598) casts a draw instant that may find this turn's land.
See [bot.md](../bot.md).

Same deals before and after, each side against `heuristic-pinned`
(`7f9090ce8b6f`): `boteval strength --tables curated --seeds 8 --seed 7800000`,
lockstep, both seatings, turn budget 60, `work/s82-cards` dump, 2026-12-24 UTC.

| side | revision | games | wins | share (95% CI) |
|---|---|---:|---:|---|
| develop | `064990c03` | 48 | 29 | 60.4% (46.3–73.0) |
| the batch | `61e85ea0e` | 48 | 29 | 60.4% (46.3–73.0) |

All 48 games had the same winner on the same turn. The strength suite was the
same too: 2182 / 2637, the same misses, none new.

**What this does not show.** Identical games mean the new prices almost never
decided anything in these decks, so this rules out harm there and nothing more. It
is no evidence that the changes win games. `heuristic-pinned` reads `harm` as well,
so a head to head on punisher decks would move both seats.

**Kept** on the unit tests: 29 punisher cards resolved both ways, the legal tests
for each upkeep, and #7598's hand from seed 7740007, which fails with the switch
off.
