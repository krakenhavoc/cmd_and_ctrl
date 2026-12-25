# Conditional land entries the bot already has fields for (#8246, S75)

It follows the checkland, slowland and battle-land shapes in
[which land to play](6654-which-land-to-play-by-the-colours-the-hand-asks-for.md).
`landEntry` reads a land's entry off its purpose, and the projection fills
those fields only when the land's one replacement carries the printed
metadata its shared constructor stamps. Lands built from a bare
`EntersTappedUnless(func)` crossed with no entry, so the bot read them as
unknown: never untapped, never a tapland, and never played early while
still untapped.

**Bond lands** (`Config.BondLandEntry`, in `config_lands.go` after
`BattleLandEntry`; off in `BaselineConfig` and as
`heuristic-without:BondLandEntry`) are a fourth shape. Morphic Pool's
"enters tapped unless you have two or more opponents" is stamped by
`effects.SelfEntersTappedUnlessTwoOrMoreOpponents` and crosses as
`land_entry_opponents_at_least: 2`. `landEntry` counts the bot's opponents
still in the game (CR 800.4a), so at a four-seat table it's an untapped
dual until two seats are out. Before, the bot spent it on a turn with
nothing to cast, beside a tapped land it could have played instead
(bot124, seed 12400003, round 2).

**Lands whose condition already had a field** are now stamped:

- The AFR creature lands (Den of the Bugbear, Hall of Storm Giants, Hive of
  the Eye Tyrant, Lair of the Hydra, Cave of the Frost Dragon). "If you
  control two or more other lands, this land enters tapped" is a
  fastland's "unless one or fewer", so it crosses as
  `land_entry_other_lands_at_most: 1`, and `fastlandWhileUntapped` plays it
  first while it's still untapped.
- Thran Portal crosses as the same field, with 2.
- Shifting Woodland and Monumental Henge cross as
  `land_entry_unless_land_types` (Forest and Plains).

A land built from a bare `EntersTappedUnless(func)` still crosses with no
entry. #8246 lists the conditions that have no field yet.

Measured in
[`../bot-measurements/8246-conditional-land-entries.md`](../bot-measurements/8246-conditional-land-entries.md).
