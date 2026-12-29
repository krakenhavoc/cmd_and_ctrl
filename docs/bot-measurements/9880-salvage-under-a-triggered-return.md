# #9880: a salvage under a triggered removal that gives more back

data144, round 11 (A, data lane), on develop `86e0720c4` (#9855), 2026-12-28 UTC.
Decks come from the `work/s82-cards` dump. Every game is lockstep and rotated,
`--block-grace 0`, turn budget 40, `--oracle-text`.

## The bad play

Seed 14410703 (table `lcc-ahoy-mateys, blc-family-matters, m3c-creative-energy,
otc-grand-larceny`), round 9. In seat 3's main phase Amphin Mutineer's enters
trigger targets seat 2's commander Gonti, Canny Acquisitor (5/5): exile it,
and its controller creates a 4/3 Salamander Warrior. Seat 2 casts Pongify at
its own Gonti (`cast spell (declared purpose) (+3.15)`). Gonti goes to the
command zone either way, the trigger fizzles, and the bot pays a card to swap
the 4/3 Salamander for a 3/3 Ape.

`SalvageNetsDoomReturn` (data86, `salvage_doom_return.go`) takes the dooming
removal's own return off the salvage's price, but read only spells. The new
switch `Config.SalvageNetsAbilityReturn` reads a triggered or activated item's
row the same way, found as `stackItemTrigger` and `stackItemRow` find it.
Amphin Mutineer's trigger row now declares its exile and the 4/3 it returns,
as Cavalier of Dawn's row does.

On a replay of the table on the branch, seat 2 passes at round 9 (Pongify at
Gonti is below the pass; the best cast is Brainstorm at +0.10) and keeps
Pongify. The game runs 13 rounds instead of 17, with the same seat winning.

## Audit games (76)

There were 20 tables at seeds 14410000 + 100·t (t = 1…20): 8 four-seat
Commander tables and 4 three-seat tables of 4 and 3 games, and 8 heads-up
tables of 4 games. The precons were drawn by a seeded shuffle (seed 144).
Settings also had `--pressure` and decision log `escalated` (the `all` mode
hits the 256 MiB per-game cap by round 6 at a four-seat table).

Results: 0 stalls, 0 draws, 0 rejected moves and 0 fallbacks across 104,204
decisions. Every game was decided (rounds 6–19).

## Head to head: `heuristic` against `heuristic-without:SalvageNetsAbilityReturn`

`boteval arena`, two chairs each, 24 deals per table in both seatings
(`on` = heuristic in chairs 1 and 3, `off` = in chairs 2 and 4), rotated.

| tables | seeds | current / baseline | share (Wilson 95%) | Elo (95%) | pairs (current both / baseline both / split) |
|---|---|---|---|---|---|
| ahoy-mateys, family-matters, creative-energy, grand-larceny | 98800000–23 | 24 / 24 | 50.0% | +0 | 0 / 0 / 24 |
| ahoy-mateys, grand-larceny, creative-energy, deadly-disguise | 98800100–23 | 24 / 24 | 50.0% | +0 | 0 / 0 / 24 |
| **all** | | **48 / 48** | **50.0% (40.2–59.8)** | **+0 (−69 to +69)** | **0 / 0 / 48** |

The switch is rare: it needs an opponent's targeted trigger with a declared
return at the bot's permanent while the bot holds a salvage. Only one deal
(98800003) changed its length.

## Against the pin (`7f9090ce8b6f`), curated, `--seeds 4`

| build | games | share (Wilson 95%) | Elo | pairs (current / pinned / split) | suite |
|---|---|---|---|---|---|
| branch | 15 / 24 | 62.5% (42.7–78.8) | +89 | 3 / 0 / 9 | 2799 / 2988, 0 new misses |
| develop `86e0720c4` | 15 / 24 | 62.5% (42.7–78.8) | +89 | 3 / 0 / 9 | 2799 / 2988, 0 new misses |

The branch and develop play the same 24 games.

## Games tally

20 audit CSVs (76 games), 4 head-to-head CSVs (96 games) and 2 strength CSVs
(48 games), 220 games in all. `games-tally.md`'s total is left for the roll-up.
