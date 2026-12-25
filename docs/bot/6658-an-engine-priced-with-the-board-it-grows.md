# An engine priced with the board it grows (#6658, #6719, S75)

`Config.PriceEngineGrowth` (`engine_growth.go`). The wipe price and a
removal target's price see the board as it stands, so Avenger of
Zendikar and six 0/1 Plants were seven small bodies: Damnation priced
1.31 against Syr Konrad's 7.42 in `judged-d3615cc7-559-s3`, and the
Plants grew with every land. Avenger's landfall row now declares
`team_counters` 1 on each `Plant`. The growth a removal denies is those
counters, at `Power + Toughness` a counter, on the creatures that stop
growing, over `growthLands` (3) lands: a removal or a sweep that takes
the source stops all of them, a sweep that takes only the creatures
stops those. A sweep adds it to what it takes from that seat; a removal
target adds the same `ScoreEval` weight of it (`boardLossScore`), so a
spot removal of the Avenger and a Farewell that also takes the Plants
compare in one unit (`judged-41e22c68-1382-s2` still takes Farewell).
`BaselineConfig()` turns it off; `heuristic-nogrowth` seats today's
heuristic without it.

`Config.PriceOpposingYield` (`opposing_yield.go`, #6719) adds, to an
opposing permanent's price as a removal target, what its declared firing
rows (ADR 0241's `fires`) yield its controller over `engineTurns` turns,
counted from the controller's side without reading a hand: `your_upkeep`
once a turn, `opponent_draw` once a turn for each live opponent of its
controller, `creature_enters` once a turn, and `combat_damage_to_player`
or `you_attack` on half the turns when its controller has a creature. One
firing is `firingValue`, the unit `engineYieldValue` prices the bot's own
engines in; the sum is weighed by `opposingYieldShare` (0.5). Before, only
the bot's own casts read the yield, so an opponent's Smothering Tithe was
any utility permanent and Sheoldred, the Apocalypse a 4/5. Rows that fire
in combat on an attack are read into the attack the bot expects, a
`self_dies` row is what killing the source gives away, and `life_gain` is
not counted here. Exquisite Blood declares nothing yet, so it is still
priced as a bare enchantment. `heuristic-noopposingyield` turns it off;
`BaselineConfig()` leaves it off.

`Config.PriceDrawEngines` (`draw_engines.go`, #6719) counts the card-draw
engines those rows left out. The catalog declares Rhystic Study
`{fires: opponent_cast, draws: 1}` (ADR 0241's amendment of 2026-12-21: one
firing for each spell an opponent of its controller casts), Guardian
Project `{fires: creature_enters, draws: 1}` and Elemental Bond
`{fires: creature_enters, draws: 1, draws_at_power: 3}`. An `opponent_cast`
row yields one firing for each opponent of its controller on each of
`engineTurns` turns, times `opponentCastUnpaidShare` (0.5), the share of
casts whose caster does not pay; for the bot's own cast and as an
opponent's removal target. An opponent's `draws_at_power` row counts its
draw on `drawsAtPowerShare` (0.5) of its firings, since the bot cannot see
the creatures in that hand. Loran of the Third Path's destroy now takes an
opponent's Rhystic Study (2.64) over a 1/1 Thopter token (2.12,
`judged-e7bdc0fd-1834-s0`). `heuristic-nodrawengines` turns it off;
`BaselineConfig()` leaves it off.
