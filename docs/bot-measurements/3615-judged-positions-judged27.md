# Judged positions, judged27 (#3615, S75)

judged25's method on develop `4c0cc390d` (roll-up 33). 240 all-heuristic
four-seat games on 20 new lineups shaped like judged18–26's (ten of two
curated or wide decks and two precons from different sets, five of three
and one, five of one and three), drawn with Python's `random.Random(285000)`
and checked against the 237 lineups listed on #3615. Table *t* (1–20)
played 12 games at seeds 285000 + 100·*t* + *g*, *g* = 0–11
(`--rotate --lockstep --block-grace 0`, turn budget 60, escalated decision
logs, decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened to their front face). 0 stalls, 0 draws, median game
12 rounds.

The sample is judged25's: windows with two or more distinct non-mana moves
and no two moves sharing a label, weighted ×4 for a seat that lost, ×3 for
rounds 4–10 (the view's `turn.number`) and ×1.5 for three or more non-mana
moves, at most one window per game and kind, and a quota per table of 5
target, 3 activate, 2 cast, 2 block, 2 attack, 1 pass/hold, 1 choice and,
on odd tables, 1 land drop (each table sampled with
`random.Random(285022 + t)`). A target window is a `pick_target` prompt or
a cast or activation whose chosen move is one of two or more picks of the
same spell or row. That is 330 windows, 296 from seats that lost. Ten
blind passes judged the sheets, two tables each (the sheet is the model
prompt's board block with the fallback marker removed, the choice's source
and the oracle text of every card in view). The 39 clear windows the bot
got wrong were re-derived by a second review with the bot's move shown:
34 kept, 4 arguable, 1 where the judge was wrong (a crew before combat that
does not compete with a free Everflowing Chalice). `suite run` reproduced
the in-game pick on 293 of the 295 windows it accepts. The other 35 accept
every legal move. The two it did not reproduce are left out of the suite.

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees |
|---|---:|---|---:|---|
| cast | 40 (22, 2) | 39 (98%, 87–100) | 1 (2%) | 34 (85%) |
| activate | 60 (27, 6) | 51 (85%, 74–92) | 9 (15%) | 39 (65%) |
| target | 100 (59, 7) | 84 (84%, 76–90) | 16 (16%) | 66 (66%) |
| block | 40 (13, 1) | 35 (88%, 74–95) | 5 (12%) | 36 (90%) |
| attack | 40 (20, 3) | 38 (95%, 83–99) | 2 (5%) | 31 (78%) |
| pass / hold | 20 (13, 1) | 20 (100%, 84–100) | 0 (0%) | 15 (75%) |
| choice | 20 (2, 5) | 20 (100%, 84–100) | 0 (0%) | 20 (100%) |
| land | 10 (4, 1) | 9 (90%, 60–98) | 1 (10%) | 8 (80%) |
| **all** | **330 (160, 26)** | **296 (90%, 86–93)** | **34 (10.3%, 7–14)** | **249 (75%)** |

29 of the 34 misses are shared with the pin. Three new issues: #7274 (an
undeclared destroy row at the bot's own permanent, fixed below for the
Seal), #7275 (a cast into a ward the bot can't pay, fixed on
`feat/bot-r11-judged27-2`) and #7276 (a mana rock cashed in for a card
while the hand still needs it, 6 windows). The other misses are windows
on #6719 (4), #7146 (3), #6724 (2), #7205 (2), #7235 (2), #6610, #6765,
#7210 and #7217, and seven single windows on #3615.

**In the suite.** 93 more `judged` positions, tagged by kind with a third
tag for the cause, `pin-miss` or `agree`: the 34 misses with the bot's
move as a reject (each with a `known-misses.txt` line; `feat/bot-r11-judged27-2`
removes the Pongify one), the 51 windows only the pin misses, and one
agreement per kind. The suite is 1607 positions.

## An undeclared destroy row at the bot's own permanent (#7274)

`Config.RemovalRowsHarmOwn` (`own_removal_row.go`, described in
[bot.md](../bot.md)). In `judged-224d5b5e-877-s1` (seed 286011, round 6,
mkc-deadly-disguise) the bot sacrificed Seal of Cleansing to destroy its own
Arcane Signet in its second main phase ("activate, mana sink last",
+0.90). Across the 240 games the Seal took the bot's own Signet, Hot
Pursuit and Mastery of the Unseen. With the switch the Seal keeps the
Signet. The window is still a known miss: the flat `ActivateBase` now
spends the mana on Boros Reckoner's first strike in main 2, where the
judge passes. `TestASealDoesNotDestroyTheBotsOwnSignet` fails with the
switch off, and `TestASealStillDestroysAnOpponentsArtifact` is its guard.
#7182's `TestSealOfCleansingIsNotSacrificedAtItself` turns this switch off
in its switch-off arm, since this switch also prices the Seal's pick of
itself as a loss.

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, lockstep, rotation, turn budget 60, Wilson 95%
intervals, no stalls, 2026-12-22 UTC.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-ownremovalflat`, judged27's table 10 (mkc-deadly-disguise holds the Seal), both seatings | 289000–289015 | 32 | 16 / 32, 50.0% (33.6–66.4), Elo +0; pairs 0 / 0 / 16 split |
| `boteval strength --tables precon` against the pin, with this switch and `feat/bot-r11-judged27-2`'s | 289600–289603 | 48 | 29 / 19, 60.4% (46.3–73.0), Elo +73; pairs 7 / 2 / 15 |
| the same deals on develop `4c0cc390d` | 289600–289603 | 48 | identical: every game the same winner on the same turn |
| strength suite | | 1607 positions | 1356 on this branch (1357 with judged27-2), the pin 551; of the 1514 older positions none changes |

The games cannot tell the fix from noise: the Seal is one card in one
deck, and its own-permanent picks are rare. It is kept because it removes
a clearly wrong decision with no regression in the suite or the games.

## A cast into a ward the bot can't pay (#7275)

`Config.CastReadsWard` (`ward_cast.go`, described in [bot.md](../bot.md)).
In `judged-6ecc1b17-1291-s0` (seed 286809, round 7, blc-family-matters) the
bot had Island and Mind Stone untapped and cast Pongify ({U}) at Hulking
Raptor, ward {2}, so the ward countered it. With the switch the cast is
declined, the window passes, and its `known-misses.txt` line goes. No other
suite position changes (1357 of 1607, the pin 551).
`TestACastSkipsAWardItCannotPayAfterTheSpell` fails with the switch off;
`TestACastPaysAWardItCanAfford` (three lands) is its guard.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-castignoresward`, judged27's table 18 (lcc-veloci-ramp-tor holds Hulking Raptor), both seatings | 289100–289115 | 32 | 17 / 32, 53.1% (36.4–69.1), Elo +22; pairs 2 / 1 / 13 split |
| `boteval strength --tables precon` against the pin, both judged27 switches | 289600–289603 | 48 | 29 / 19, 60.4% (46.3–73.0), Elo +73; identical to develop game for game |

The games cannot tell it from noise; it is kept for the clearly wrong cast
it removes, with no regression.

## Life bars as a share of the starting life (#7192, life1)

`Config.ScaleLifeToStart` (`start_life.go`; off = `heuristic-fixedlife`):
`BlockChumpLife` and `DangerLife` (with the life curve, `BlockCardTradeLife`
and the floors pegged to `DangerLife`) are shares of the starting life, so
a 20-life duel chumps at 4 and a 40-life table keeps 8. Tests:
`start_life_test.go` (on 12 facing 7 at 20 life the Firebrand chump is not
made, and is with the switch off; on 8 it still is; at 40 life the same
chump both ways) and `start_life_internal_test.go` (the bars at 40, 30, 20
and with no settings).

Standard 1v1 through `botarena.Play` with `StartingLife: 20`, the curated
Standard decks (`standard-goblin-rush`, `standard-overgrowth`) from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened,
four lineups (both mirrors and both cross seatings), lockstep, `BlockGrace`
off, turn budget 40, each deal in both seatings, on develop `38266901b`
plus the change, 2026-12-22 UTC. A "needless chump" is the issue's count:
a `chump to survive` block whose blocker dies and attacker lives, with the
bot on 5 or more life after taking every attacker at it unblocked.

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| self-play, both seats `heuristic-fixedlife` (before) | 200100–200119 | 160 | 278 true chumps, 30 needless; mean game 8.19 turns | |
| self-play, both seats with the switch (after) | 200100–200119 | 160 | 238 true chumps, 2 needless; mean game 8.15 turns | |
| head to head against `heuristic-fixedlife` | 210000–210039 | 320 | 168 / 320, 52.5% (47.0–57.9), Elo +17; needless chumps 0 (the change) against 50 | 11 / 3, 146 split |
| `boteval strength --seeds 8` against the pin, curated 4-player Commander tables | 1000–1007 | 48 | 31 / 48, 64.6% (50.4–76.6), Elo +104, the same as `--current heuristic-fixedlife`: all 48 games the same winner on the same turn | 8 / 1, 15 split |
| strength suite | | 1,514 positions | 1299 with the switch on and off, pin 538, no new miss | |

The count reads printed power only, so it is an approximation of the
issue's. The Commander tables start at 40, so the switch changes nothing there by
construction, and the games agree.

`Config.ScaleReserveLife` (#7192's reserve slice, off =
`heuristic-fixedreserve`): `ReserveLife` (25) scales the same way, so a
20-life duel keeps a body home under 13 instead of from its first turn.
`start_life_reserve_test.go`: at 18 of 20 the last 4/4 attacks (home with
the switch off); at 12 of 20, and at 18 of 40, it stays home. Same harness
as above:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| self-play, both seats with both switches | 200100–200119 | 160 | 220 true chumps, 2 needless; mean game 7.95 turns (8.15 with the life bars alone) | |
| head to head against `heuristic-fixedreserve` | 220000–220039 | 320 | 163 / 320, 50.9% (45.5–56.4), Elo +6 | 4 / 1, 155 split |
| `boteval strength --seeds 8` against the pin | 1000–1007 | 48 | as above: the same 48 games | |

The head to head is noise. The switch is kept because a duel seat at 18
of 20 holding its only creature home against a 1/1 is the 40-life bar
read at the wrong table, and nothing regresses.

## The rest of #7274: an own fight, an own flicker, and first strike after combat (follow3)

`Config.FightRowsHarmOwn` (`own_fight_row.go`), `Config.OwnFlickersPriced`
(`flicker_picks.go`) and `Config.IdleKeywordGrants`
(`idle_keyword_grant.go`), described in [bot.md](../bot.md). Stacked on
`feat/bot-r11-judged27-2`, which holds the positions. Each of #7274's three
judged27 windows now passes and leaves `known-misses.txt`, and
`TestJudged7274Positions` holds each to its own switch:

- `judged-c55638c9-1273-s1`: Wayta no longer fights the bot's own Pantlaza
  with no enrage payoff on the board (`heuristic-ownfightflat` fights);
- `judged-91a9b25e-1500-s2`: Eldrazi Confluence is no longer cast with three
  flickers at the bot's own tapped Endbringer (`heuristic-ownflickerflat`
  casts it at +2.40);
- `judged-224d5b5e-877-s1`: with the Seal held (`RemovalRowsHarmOwn`), Boros
  Reckoner's first strike is no longer bought in main 2
  (`heuristic-idlekeywordgrant` buys it).

Unit tests: `TestWaytaDoesNotFightItsOwnCreaturesForNothing` and
`TestFirstStrikeAfterCombatWaits` fail with their switch off;
`TestWaytaStillFightsItsOwnCreaturesForAnEnragePayoff` and
`TestFirstStrikeBeforeCombatIsNotHeldByTheRule` are the guards.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-ownfightflat`, two tables (lcc-veloci-ramp-tor, m3c-eldrazi-incursion, mkc-deadly-disguise, mkc-blame-game; lcc-veloci-ramp-tor, mkc-revenant-recon, mkc-deep-clue-sea, blc-squirreled-away) | 291000–291007 | 32 | 16 / 32, 50.0% (33.6–66.4), Elo +0; pairs 0 / 0 / 16 split |
| the same against `heuristic-ownflickerflat` | 291000–291007 | 32 | 16 / 32, 50.0% (33.6–66.4), Elo +0; pairs 0 / 0 / 16 split |
| the same against `heuristic-idlekeywordgrant` | 291000–291007 | 32 | 16 / 32, 50.0% (33.6–66.4), Elo +0; pairs 0 / 0 / 16 split |
| `boteval strength --tables precon` against the pin | 291600–291603 | 48 | 27 / 21, 56.2% (42.3–69.3), Elo +44; pairs 8 / 5 / 11 |
| the same deals on `feat/bot-r11-judged27-2` | 291600–291603 | 48 | identical: every game the same winner on the same turn |
| strength suite | | 1607 positions | 1362 on this branch against judged27-2's 1359 (the three windows), the pin 551, no new miss |

The games cannot tell any of the three from noise: each is a rare window in
one or two decks. They are kept because each removes a clearly wrong
decision with no regression in the suite or the games.

## A block that kills an engine attacker (#7141, follow3)

`Config.BlockKillsYield` (`block_value.go`, described in [bot.md](../bot.md)),
with Esper Sentinel's tax draw declared `{fires: opponent_cast, draws: 1}`.
In `judged-6c71faf3-969-s2` (judged24, seed 241003, round 6,
m3c-graveyard-overdrive) the bot let Esper Sentinel through rather than
trade Eternal Witness (its enter trigger spent) with it. The kill was the
Sentinel's board value, 1.74, against the Witness's 3.05. With the yield
it is 3.54, the trade is declared (+0.61), and the position leaves
`known-misses.txt`. `TestBlocks7141EnginePosition` holds it to the switch,
and `TestABlockTradesWithATaxEngine` (a 2/1 against a 1/1 with the row)
fails with the switch off. The 50 frozen views that hold Esper Sentinel
gain `fires` on its row additively (checked by stripping it and comparing
the decompressed bytes).

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-blockkillbody`, the wide decks holding Esper Sentinel (atraxa-superfriends, azorius-counters, group-hug, mardu-vampires; selesnya-tokens, azorius-counters, mardu-vampires, group-hug), both seatings | 292000–292007 | 32 | 16 / 32, 50.0% (33.6–66.4), Elo +0; pairs 0 / 0 / 16 split |
| `boteval strength` against the pin, curated | 292600–292607 | 48 | 31 / 17, 64.6% (50.4–76.6), Elo +104; pairs 9 / 2 / 13 |
| the same deals on `feat/bot-r11-judged24-1` | 292600–292607 | 48 | identical: every game the same winner on the same turn |
| strength suite | | 1638 positions | 1360 against judged24-1's 1359 (the Sentinel window), the pin 563, no new miss |

The games cannot tell it from noise. It is kept because it removes a
clearly wrong decision with no regression in games or the suite.

Limited and the pin in 1v1 (#7192, life2). `start_life_1v1_test.go`
(`TestStartLifeOneVOneHeadToHead`, gated by `AISEAT_GAME_TESTS`) plays
`H2H_ON` against `H2H_OFF` at 20 life. Limited deals are pairs of
neighbouring seats of a c2d fixture draft, drafted and built by the draft
bot. `H2H_DECKS=standard` deals the two curated Standard decks instead.
Each deal is played four times: each contestant on each deck, in each
seating. Lockstep, turn budget 40, on `feat/bot-r11-life1-2`, 2026-12-22 UTC:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| Limited, `heuristic` vs `heuristic-fixedlife` | drafts 230000–230039 | 640 | 325 / 640, 50.8% (46.9–54.6), Elo +5 | 0 / 1, 159 split |
| Limited, `heuristic` vs `heuristic-fixedreserve` | drafts 230000–230039 | 640 | 324 / 640, 50.6% (46.8–54.5), Elo +4 | 0 / 0, 160 split |
| Limited, `heuristic` vs the pin | drafts 230000–230039 | 640 | 373 / 640, 58.3% (54.4–62.0), Elo +58 | 10 / 0, 150 split |
| Limited, `heuristic-fixedlife` vs the pin | drafts 230000–230039 | 640 | 364 / 640, 56.9% (53.0–60.7), Elo +48 | 8 / 1, 151 split |
| Standard, `heuristic` vs the pin | 240000–240019 | 240 | 136 / 240, 56.7% (50.3–62.8), Elo +47 | 7 / 0, 53 split |
| Standard, `heuristic-fixedlife` vs the pin | 240000–240019 | 240 | 128 / 238 (2 undecided), 53.8% (47.4–60.0), Elo +26 | 7 / 4, 49 split |
| `boteval strength --seeds 8`, Commander, `heuristic` and `heuristic-fixedlife` vs the pin | 1000–1007 | 48 each | 31 / 48, Elo +104 both ways, all 48 games the same winner on the same turn; suite 1299 / 1514, no new miss | |

Drafted decks decide most Limited deals: in most of them each deck won with
either policy. The switches change many games: 56 of the 160 deals have
another result against the pin with `ScaleLifeToStart` off. The win rate
does not move outside noise, in Limited or in Standard. Against the pin,
the 1v1 lead is higher with the switches on in both formats.
