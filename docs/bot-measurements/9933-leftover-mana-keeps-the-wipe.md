# #9933: leftover mana keeps the wipe

data148, round 11 (A, data lane), on develop `fbb733bd6` (roll-up 144),
2026-12-28 UTC. Decks come from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened to their front face. Every game is
lockstep and rotated.

## The bad play

Seed 14810300, round 4, seat 3 (otc-grand-larceny), its own second main
phase. The table was m3c-graveyard-overdrive, mkc-blame-game, dsc-death-toll
and otc-grand-larceny. The bot was on 39 life with no creatures, 3 mana and
8 cards in hand. It cast Toxic Deluge for X=5 at Zulaport Cutthroat 1/1, a
face-down 2/2 and Winter, Cynical Opportunist 2/5 (a commander):
`cast wipe, leftover mana (+0.10)`.

The wipe's price was under `PassThreshold` (0.25). It went through on the
leftover-mana bar (ADR 0126 §5) because the mana would empty. #6696
(`leftover_answers.go`) keeps targeted removal off that bar, since the card
keeps. A sweep names no target, so it never asked there. The Deluge's
"pay X life" isn't a declared cost, so `costsOnlyManaAndTaps` let it through
too.

`Config.LeftoverKeepsWipes` (`leftover_wipes.go`) keeps a non-permanent cast
whose sweep removes an opposing permanent off the leftover bar. It doesn't
apply while an opponent's item is on the stack, or when the sweep removes no
opposing permanent (Aetherize with nothing attacking, cast for Arcane
Bombardment's copy). It's on in `DefaultConfig` and off in the baseline.
`TestLeftoverManaDoesNotSpendAWipe` pins a cut-down board: one opposing 4/4
at X=4 prices the Deluge at about +0.15. The bot casts it with the switch
off and passes with it on. `TestLeftoverKeepStillWipesABoard` checks that a
wipe worth its price is still cast.

On a replay of the seed, the bot passes on turn 4 and casts the Deluge on
turn 5 at its own price (`cast wipe (+6.98)`) against a larger board.

## Audit games (48)

There were 12 four-seat tables at seeds 14810000 + 100·t (t = 1…12), 4 games
each, with the 24 precons drawn twice by a seeded shuffle (seed 148). Settings
were `--block-grace 0`, turn budget 40, `--oracle-text`, `--pressure` and
decision log `escalated`. Results: 0 stalls, 0 draws, 0 rejected moves and
0 fallbacks across 102,890 decisions. Every game was decided (turns 8–19,
median 12). This was the only one of the 46 casts priced `cast wipe` that went on the leftover
bar. The audit games were run with `--no-tally`.

## Head to head: `heuristic` against `heuristic-without:LeftoverKeepsWipes`

`boteval strength`, every deal played in both seatings (two chairs each),
turn budget 40, seeds 14830000–011, on four tables with several wipes each:

| table | games | current wins | share (Wilson 95%) |
|---|---:|---:|---|
| otc-grand-larceny, dsc-death-toll, mkc-blame-game, m3c-graveyard-overdrive | 24 | 12 | 50.0% (31.4–68.6) |
| dsc-miracle-worker, m3c-eldrazi-incursion, otc-desert-bloom, blc-animated-army | 24 | 12 | 50.0% (31.4–68.6) |
| dsc-endless-punishment, mkc-deadly-disguise, lcc-explorers-of-the-deep, otc-grand-larceny | 24 | 12 | 50.0% (31.4–68.6) |
| m3c-tricky-terrain, dsc-death-toll, blc-family-matters, mkc-deep-clue-sea | 24 | 12 | 50.0% (31.4–68.6) |
| **all** | **96** | **48** | **50.0% (40.2–59.8), Elo +0 (−69 to +69)** |

Pairs: 48 split and none won by the same policy in both seatings, so the
switch decided no game. That's expected for a window seen once in 48 games.
The switch ships on because it removes a clearly wrong decision, which the
unit test pins.

## Against the pin

`boteval strength --tables curated --seeds 4` against pin `7f9090ce8b6f`, run
on the branch and on develop `fbb733bd6`: both play the same 24 games. The
result is 14 / 24, 58.3% (38.8–75.5), Elo +58, with pairs 2 / 0 / 10 split.

Suite: 2804 / 2993 on both, with the same 189 misses: the switch changes no
position's answer.

## Games tally

The games tally has 120 games on the branch: the 96-game head to head and the
24 games against the pin. The audit games, the develop run against the pin
and the one-game replay were run with `--no-tally`.
