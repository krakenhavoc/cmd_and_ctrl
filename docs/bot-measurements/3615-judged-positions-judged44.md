# Judged positions, judged44 (#3615, S75)

judged42's method on develop `36fa57787` (roll-up 48), with precon decks
only. 144 all-heuristic four-seat games on 12 new lineups of four of the
24 precon decks, each from a different Commander set, drawn with Python's
`random.Random(7501000)` and weighted toward the decks the lineups listed
on #3615, #6980 and this file played least; none is one of those lineups
or one of the six `--tables precon` lineups. Table *t* (1–12) played 12
games at seeds 7501000 + 100·*t* + *g*, *g* = 0–11 (`--rotate --lockstep
--block-grace 0 --decision-log --decision-log-mode all`, turn budget 60,
decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened to their front face and its art-series rows dropped).
No earlier round used these seeds. 0 stalls, 0 draws.

| table | decks |
|---|---|
| T1 | dsc-death-toll, lcc-ahoy-mateys, mkc-deep-clue-sea, otc-grand-larceny |
| T2 | dsc-death-toll, lcc-ahoy-mateys, blc-peace-offering, otc-quick-draw |
| T3 | lcc-veloci-ramp-tor, mkc-deep-clue-sea, dsc-endless-punishment, m3c-eldrazi-incursion |
| T4 | lcc-blood-rites, mkc-deep-clue-sea, m3c-creative-energy, blc-animated-army |
| T5 | m3c-creative-energy, lcc-ahoy-mateys, otc-most-wanted, mkc-deep-clue-sea |
| T6 | blc-family-matters, mkc-revenant-recon, m3c-graveyard-overdrive, otc-grand-larceny |
| T7 | mkc-deep-clue-sea, lcc-blood-rites, m3c-tricky-terrain, dsc-miracle-worker |
| T8 | mkc-deadly-disguise, lcc-ahoy-mateys, otc-most-wanted, m3c-graveyard-overdrive |
| T9 | dsc-miracle-worker, otc-grand-larceny, lcc-ahoy-mateys, m3c-eldrazi-incursion |
| T10 | lcc-explorers-of-the-deep, otc-desert-bloom, dsc-miracle-worker, mkc-deep-clue-sea |
| T11 | blc-family-matters, mkc-deadly-disguise, dsc-miracle-worker, m3c-creative-energy |
| T12 | m3c-tricky-terrain, mkc-deadly-disguise, dsc-jump-scare, lcc-veloci-ramp-tor |

The sample is judged42's: windows with two or more distinct non-mana
moves and no two moves sharing a label, ×4 for a seat that lost (178 of
the 198 windows), ×3 for rounds 4–10, ×1.5 for three or more non-mana
moves, at most one window per game and kind, and a quota per table of 5
target, 3 activate, 2 cast, 2 block, 2 attack, 1 pass/hold, 1 choice and,
on odd tables, 1 land drop (each table sampled with `random.Random(7501022
+ t)`). London mulligan bottoms, trigger orders and commander returns are
left out. That is 198 windows. Twelve blind passes judged the sheets, one
table each (the board, hands, graveyards, commander damage, the stack, the
last 30 log lines, the moves without mana taps and the oracle text of
every card in view). Three second reviews re-derived the 21 clear windows
the bot got wrong, with its move shown and the log of the rest of the
turn: 16 kept, 4 arguable and 1 where the judge was wrong (Path to Exile
held through an opponent's end step that was not the last before the
bot's turn). `suite run` reproduced the in-game pick on all 114 clear
windows.

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees |
|---|---:|---|---:|---|
| cast | 24 (6, 0) | 16 of 18 (89%, 67–97) | 2 (8%) | 11 (61%) |
| activate | 36 (16, 2) | 12 of 18 (67%, 44–84) | 6 (17%) | 9 (50%) |
| target | 60 (21, 7) | 26 of 32 (81%, 65–91) | 6 (10%) | 15 (47%) |
| block | 24 (7, 4) | 13 of 13 (100%, 77–100) | 0 (0%) | 12 (92%) |
| attack | 24 (13, 1) | 10 of 10 (100%, 72–100) | 0 (0%) | 9 (90%) |
| pass / hold | 12 (2, 0) | 10 of 10 (100%, 72–100) | 0 (0%) | 8 (80%) |
| choice | 12 (2, 2) | 6 of 8 (75%, 41–93) | 2 (17%) | 6 (75%) |
| land | 6 (1, 0) | 5 of 5 (100%, 57–100) | 0 (0%) | 5 (100%) |
| **all** | **198 (68, 16)** | **98 of 114 (86%, 78–91)** | **16 (8.1%, 5–13)** | **75 (66%)** |

The overall rate, 8.1% (5–13), overlaps judged42's 9.7% (7–13) and
judged39's 6.4% (4–10). Activations and targets again carry 12 of the 16
misses, and the activation misses are again mostly a flat-priced row that
spends a card or mana for little: Enhanced Surveillance exiled to shuffle a
small graveyard back, Currency Converter tapped with nothing exiled with
it, Tocasia's Dig Site and Nephalia Drownyard tapping out, Temple Bell
giving an empty-handed last opponent a card, and a Clue over Thrilling
Discovery at 7 life. The pin misses 39 of the 114 clear windows, 15 of
the 16 misses among them, so today's lead is 23 windows.

Four miss classes are new: #7458 (a row that exiles its own source is
never charged for it, so Enhanced Surveillance went for a flat +0.50;
fixed below), #7459 (Currency Converter tapped with no card exiled with
it; open, because the Converter's link never reaches the view's
`exiled_with`), #7460 (a replacement-order prompt answered in listed
order, so two Giselas doubled before halving; open) and #7461 (creatures
cast into the bot's own Marauding Raptor; fixed on
`feat/bot-r11-judged44-2`). The other misses are a window on #6719 (Ugin's
−3 at a 1/3) and ten single windows on #3615.

| window | kind | seed, table, round (deck) | issue |
|---|---|---|---|
| `judged-14c6820c-1537-s3` | target | 7501810, T8, round 9 (lcc-ahoy-mateys) | #3615 |
| `judged-1863c718-730-s0` | choice | 7501105, T1, round 5 (otc-grand-larceny) | #3615 |
| `judged-25fe3ebc-943-s1` | activate | 7501400, T4, round 6 (mkc-deep-clue-sea) | #3615 |
| `judged-3352abb7-1747-s0` | activate | 7502003, T10, round 9 (otc-desert-bloom) | #3615 |
| `judged-36d18f18-797-s0` | activate | 7501607, T6, round 5 (mkc-revenant-recon) | #7459 |
| `judged-3c0bc43a-729-s1` | target | 7501302, T3, round 5 (m3c-eldrazi-incursion) | #6719 |
| `judged-5750cfee-752-s0` | activate | 7502109, T11, round 5 (m3c-creative-energy) | #3615 |
| `judged-5beb7d33-1551-s3` | target | 7501606, T6, round 8 (mkc-revenant-recon) | #3615 |
| `judged-6548238f-1413-s1` | choice | 7502107, T11, round 8 (dsc-miracle-worker) | #7460 |
| `judged-6c41bead-485-s1` | cast | 7501210, T2, round 4 (otc-quick-draw) | #3615 |
| `judged-94ad605c-984-s3` | target | 7502007, T10, round 6 (lcc-explorers-of-the-deep) | #3615 |
| `judged-c371cfdd-1103-s2` | activate | 7501605, T6, round 6 (mkc-revenant-recon) | #7458 |
| `judged-d1c33589-1332-s3` | cast | 7501510, T5, round 9 (lcc-ahoy-mateys) | #7461 |
| `judged-eb525546-2089-s0` | activate | 7501703, T7, round 10 (lcc-blood-rites) | #3615 |
| `judged-f5afe63e-339-s1` | target | 7501508, T5, round 3 (lcc-ahoy-mateys) | #3615 |
| `judged-f5e81586-1154-s2` | target | 7501910, T9, round 7 (dsc-miracle-worker) | #3615 |

**In the suite.** 48 more `judged` positions, tagged by kind with a third
tag, `miss`, `pin-miss` or `agree`: the 16 misses with the bot's move as
a reject (each with a `known-misses.txt` line until a fix removes it),
the 24 clear windows only the pin misses, and one agreement per kind. On
develop `36fa57787` plus the positions today's heuristic passes 1900 of
2293 and the pin 706.

## A row that exiles its own source pays for it (#7458)

`Config.ChargeExileSelf` (`exile_self_cost.go`, [bot.md](../bot.md)) charges
a row of the bot's own that exiles its source from the battlefield
`selfSacrificeCost`, where the source is a creature or has a static
ability row. Off, as the arena's `heuristic-freeexileself`, Enhanced
Surveillance's undeclared shuffle row priced the flat +0.50 with the
enchantment free, and the bot exiled it (`judged-c371cfdd-1103-s2`). With
it that window passes and leaves `known-misses.txt`, and no other position
changes: 1901 of 2293. `TestEnhancedSurveillanceIsKept` pins the window
(it fails with the switch off) and
`TestExileSelfChargedReadsOnlyABattlefieldSource` the reading; #7183's
Hourglass of the Lost tests hold its undeclared exile row at its old
price. Head to head on T6 (Enhanced Surveillance's mkc-revenant-recon) and
T5 (mkc-deep-clue-sea's), both seatings, rotated, lockstep, seeds
7505000–7505015 and 7505100–7505115, 64 games: 33 / 64, 51.6% (39.6–63.4),
Elo +11, pairs 2 / 1 / 29 split. Against the pin, `boteval strength
--tables precon --seeds 4`, seeds 7507000–7507003, 48 games: 28 / 48,
58.3% (44.3–71.2), Elo +58, pairs 7 / 3 / 14, identical game for game to
develop.
## A creature whose {T} saves one stays home (#7538)

`Config.AttackKeepsSavers` (`attack_keeps_savers.go`; off =
`heuristic-saversattack`). A creature without vigilance whose {T} row
declares a save (protection, hexproof, shroud or indestructible on a
target until end of turn, or a `protect` or `survive` answer for others)
is offered no attack, except at a seat an all-in swing kills that it no
longer kills with that creature home. Tests: `TestMotherOfRunesStaysHomeWithoutAKill`
(a Bear attacking a seat at 40: Mother stays home, and swings with the
switch off), `TestMotherOfRunesAttacksWhenTheKillNeedsHer` (the seat at 3:
she joins the Bear; at 2 the Bear kills alone and she stays home),
`TestAVigilantSaverAttacksAsUsual`, and the whole-engine
`TestMotherOfRunesViewDeclaresATapSave` (the real catalog row shows the
purpose the filter reads).

Measured 2026-12-23 UTC on develop `cb44bff1a` plus the change, decks from
the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened, lockstep, `BlockGrace` off, turn budget 60, `GOMAXPROCS` fixed
(#7387), Wilson 95% intervals:

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-saversattack`, chairs A,B,A,B then B,A,B,A on each deal; tables (mono-white-weenie, boros-voltron, selesnya-tokens, mono-green-stompy) and (boros-voltron, mono-white-weenie, esper-control, golgari-reanimator), so each policy holds one Mother of Runes deck | 538000 + 100·table + 0…15 | 64 | 33 / 31, 51.6% (39.6–63.4), Elo +11; deal pairs 1 / 0 / 31 split; 0 stalls |
| `boteval strength --seeds 8` (curated) against the pin, `GOMAXPROCS=2` | 1000–1007 | 48 | 25 / 48 on both develop and the branch; 48 games the same winner, 47 on the same turn |
| strength suite | | 2,503 | 2,054 on both, no new miss |

The change is kept for the wrong attack it removes, with no win-rate cost.
