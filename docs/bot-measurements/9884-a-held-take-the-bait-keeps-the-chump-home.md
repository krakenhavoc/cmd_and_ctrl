# #9884: a held Take the Bait keeps the chump home

data147, round 11 (A, data lane), on develop `86e0720c4` (#9855), 2026-12-28 UTC.
Decks come from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened to their front face. Every game is lockstep and rotated.

## The bad play

Seed 14711402, round 12, a three-seat table (dsc-miracle-worker,
mkc-blame-game, lcc-veloci-ramp-tor, rotated). mkc-blame-game is on 7 life
with Take the Bait ({2}{R}{W}) in hand, and Plains, Mountain, Spectator
Seating and Arcane Signet untapped. Zacama, Pantlaza, Scion of Calamity,
Illustrious Wanderglyph, Wayta and six Gnomes attack it. It blocks Scion of
Calamity with Nelly Borca, its commander ("block: chump to survive"), and then
casts Take the Bait ("cast shield, shield: prevents lethal combat damage"),
which prevents all the combat damage anyway.

`heldCombatFog` (`block_fog.go`, `Config.BlockHeldFog`) is the block side's
"a Fog in hand covers this" test. It accepted a card only if `isShieldSpell`
did, and `isShieldSpell` turns away a spell that declares anything beyond
defensive answers: Take the Bait also declares `combat_grant`. #7169 taught the
cast side (`Policy.shieldSpell`, `Config.ShieldsWithExtras`) to cast such a
shield. The block side never saw it.

The new switch `Config.HeldFogReadsFullShields` has `heldCombatFog` use
`Policy.shieldSpell`. It is on in `DefaultConfig` and off in the baseline.
`TestTakeTheBaitInHandKeepsTheCommanderFromChumping`
(`block_fog_full_shield_test.go`) pins the seed's board, cut down: with the
switch on, no block; with it off, Nelly chumps.

On a replay of the seed's table, Nelly no longer chumps. It blocks Illustrious
Wanderglyph as "block: trade (+3.40)", which the block prices on its own, since
Take the Bait prevents damage to the player and not to creatures. The four
games end on the same turns with the same winners.

`half_life_fog.go` also uses the strict test. That's left as it is and noted on
the issue.

## Audit games (88)

There were 22 tables at seeds 14710000 + 100·t (t = 1…22), 4 games each: 12
four-seat Commander tables, 4 three-seat tables and 6 heads-up tables. The
precons were drawn by a seeded shuffle (seed 147). Settings were
`--block-grace 0`, turn budget 40, `--oracle-text`, `--pressure` and decision
log `escalated`.

Results: 0 stalls, 0 draws, 0 rejected moves and 0 fallbacks across 138,849
decisions. Every game was decided (turns 6–18, median 12).

Of the 7 shield casts in those games, this was the only one that followed a
chump block.

## Head to head: `heuristic` against `heuristic-without:HeldFogReadsFullShields`

`boteval strength`, every deal played in both seatings (two chairs each), on
four tables that each hold Take the Bait (mkc-blame-game or
mkc-deadly-disguise), seeds 14790000–011.

| table | games | current wins | share (Wilson 95%) |
|---|---:|---:|---|
| mkc-blame-game, mkc-deadly-disguise, mkc-deep-clue-sea, mkc-revenant-recon | 24 | 12 | 50.0% (31.4–68.6) |
| mkc-blame-game, otc-most-wanted, dsc-death-toll, lcc-blood-rites | 24 | 13 | 54.2% (35.1–72.1) |
| mkc-deadly-disguise, m3c-eldrazi-incursion, blc-animated-army, otc-quick-draw | 24 | 12 | 50.0% (31.4–68.6) |
| mkc-blame-game, blc-peace-offering, lcc-veloci-ramp-tor, m3c-creative-energy | 24 | 12 | 50.0% (31.4–68.6) |
| **all** | **96** | **49** | **51.0% (41.2–60.8), Elo +7 (−62 to +76)** |

Pairs: the same policy won both seatings in 1 deal (the change), and 47 split.
The result is inside noise. The switch ships on because it removes a clearly
wrong decision, which the unit test pins.

## Against the pin

`boteval strength --tables curated --seeds 8 --seed 14740000` against pin
`7f9090ce8b6f`, run on the branch and on develop `86e0720c4`: both play the same
48 games. The result is 31 / 48, 64.6% (50.4–76.6), Elo +104 (+3 to +206), with
pairs 11 / 4 / 9 split.

Suite: 2799 / 2988 on both, with 0 new misses: the switch changes no
position's answer.

## Games tally

The games tally has 232 games on the branch: the 88 audit games, the 96-game
head to head and the 48 games against the pin. The develop run against the pin
(48 games) and a 4-game replay were run with `--no-tally`.
