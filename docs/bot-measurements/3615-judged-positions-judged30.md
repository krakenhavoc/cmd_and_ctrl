# Judged positions, judged30 (#3615, S75)

judged28's method on develop `543f0a039` (roll-up 35 plus #7271). 240
all-heuristic four-seat games on 20 new lineups shaped like judged28's
(ten of two curated or wide decks and two precons from different sets,
five of three and one, five of one and three), drawn with Python's
`random.Random(470000)` and checked against the 342 lineups listed on
#3615, #6980 and this file; none is judged29's either. Table *t* (1–20)
played 12 games at seeds 470000 + 100·*t* + *g*, *g* = 0–11 (`--rotate
--lockstep --block-grace 0`, turn budget 60, escalated decision logs,
decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened to their front face and its art-series rows
dropped). No earlier round used these seeds. 0 stalls, 0 draws.

The sample is judged28's: windows with two or more distinct non-mana
moves and no two moves sharing a label, ×4 for a seat that lost, ×3 for
rounds 4–10, ×1.5 for three or more non-mana moves, at most one window
per game and kind, and a quota per table of 5 target, 3 activate, 2
cast, 2 block, 2 attack, 1 pass/hold, 1 choice and, on odd tables, 1
land drop (each table sampled with `random.Random(470022 + t)`). Trigger
orders and commander returns are left out; unlike judged29, a London
mulligan's bottom pick was not (one target window). That is 330
windows, 292 from seats that lost. Ten blind passes judged the sheets,
two tables each. Two second reviews re-derived the 16 clear windows the
bot got wrong, with its move shown and the log of the rest of the turn:
11 kept, 3 arguable, 2 where the judge was wrong (the bot attacked with
the stolen Junk Winder a moment later, and a block the judge read alone
was the first of a triple block that killed Thalia). For a kept miss the
accepted moves are the judge's and the reviewer's together. `suite run`
reproduced the in-game pick on every window with a narrower label.

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees | judged29 misses | judged28 misses | judged27 misses | judged26 misses |
|---|---:|---|---:|---|---:|---:|---:|---:|
| cast | 40 (21, 0) | 39 (98%, 87–100) | 1 (2%) | 36 (90%) | 2% | 10% | 2% | 15% |
| activate | 60 (25, 5) | 58 (97%, 89–99) | 2 (3%) | 56 (93%) | 2% | 5% | 15% | 10% |
| target | 100 (35, 15) | 94 (94%, 88–97) | 6 (6%) | 87 (87%) | 10% | 6% | 16% | 5% |
| block | 40 (17, 4) | 40 (100%, 91–100) | 0 (0%) | 39 (98%) | 8% | 5% | 12% | 5% |
| attack | 40 (24, 0) | 39 (98%, 87–100) | 1 (2%) | 36 (90%) | 2% | 10% | 5% | 2% |
| pass / hold | 20 (10, 2) | 20 (100%, 84–100) | 0 (0%) | 19 (95%) | 5% | 0% | 0% | 10% |
| choice | 20 (4, 3) | 19 (95%, 76–99) | 1 (5%) | 17 (85%) | 0% | 10% | 0% | 0% |
| land | 10 (5, 0) | 10 (100%, 72–100) | 0 (0%) | 9 (90%) | 10% | 0% | 10% | 0% |
| **all** | **330 (141, 29)** | **319 (97%, 94–98)** | **11 (3.3%, 2–6)** | **299 (91%)** | 5.5% (3–8) | 6.4% (4–10) | 10.3% (7–14) | 6.7% (4–10) |

The arguable count holds the 138 windows the blind passes called
arguable and the 3 clear ones the review set aside. The overall rate,
3.3% (2–6), is the lowest judged rate so far (3.0% without the mulligan
window), but its interval overlaps judged29's, judged28's, judged26's
and judged25's, so it cannot be told from them. Part of the drop is the
judging, as judged25 found: these passes called only 163 windows clear,
and accepted more moves in many of them, so the pin's agreement (91%)
is higher than in any earlier round (78–79%) and today's lead is 20
windows, not 50. Target picks are again the highest kind (6 of 11
misses). 9 of the 11 misses are shared with the pin. Three classes are
new: #7301 and #7303 (fixed below) and #7302 (a Sylvan Library pick). The
other misses are windows on #6764 (2: Currency Converter, and Oblivion
Sower, which the queued `feat/bot-r11-older3-1` fixes), #7147 (2), #7296,
and three single windows on #3615: Gonti sent into a seat that
double-blocks it while another seat has one 1/1, a London bottom that
keeps one land and bottoms the mana creature, and a reanimation cast over
a Chandra's Ignition that clears five opposing creatures.

**In the suite.** 41 more `judged` positions, tagged by kind with a third
tag for the reviewer's cause, `pin-miss` or `agree`: the 11 misses, with
the bot's move as a reject (each has a `known-misses.txt` line until a
fix below removes it), the 22 clear windows only the pin misses, and one
agreement per kind. The whole suite is 1559 positions: on develop,
today's heuristic passes 1351 and the pin 555.

## An Equipment stays on the attacker it is on (#7301)

`Config.EquipStaysOnAttacker` (`equip_reattach.go`) declines an optional
trigger that would move the bot's own Equipment onto a creature that just
entered (Sword of the Squeak; Inventor's Goggles, Hero's Blade and
Quintessential Katana ask the same), on the bot's own turn before
attackers, while the Equipment is on its untapped creature that can
attack, unless the Equipment grants haste. Off, as the arena's
`heuristic-equipfollowsentry`, the prompt kept the may's default yes:
Sword of the Squeak left Rose Room Treasurer, a hasty 10/9 about to
attack, for a summoning-sick Squirrel token (`judged-9ea977e1-1215-s0`).
With it that window passes and leaves `known-misses.txt`; no other
position changes: 1352 of 1559. `TestEquipStaysOnTheAttacker` pins the
window with the switch on and off, and two guards keep the yes: a tapped
host, and the postcombat main.

| measurement | seeds | games | result |
|---|---|---|---|
| head to head against `heuristic-equipfollowsentry`, two tables of decks with Sword of the Squeak or an "attach to it" Equipment (the four Bloomburrow precons; blc-animated-army, mono-green-stompy, blc-squirreled-away, otc-most-wanted), both seatings, rotated | 473000–473015, 473100–473115 | 64 | 32 / 64, 50.0% (38.1–61.9), Elo +0; pairs 0 / 0 / 32 split |
| `boteval strength --tables precon` against the pin, with the change | 473600–473603 | 48 | 21 / 48, 43.8% (30.7–57.7), Elo −44; pairs 1 / 4 / 19 split |
| the same deals without it (`--current heuristic-equipfollowsentry`) | 473600–473603 | 48 | identical: every game the same winner on the same turn |

The games cannot tell the fix from noise: the prompt is rare, and every
head-to-head deal was won by the same seat in both seatings. The pin's
share on these deals is develop's too, game for game. The change is kept
because it removes a clearly wrong decision with no regression in the
suite or the games.

## A tap row is used before the stack destroys its source (#7303)

`Config.DoomedTapRows` (`doomed_tap.go`) lets an activated row whose
costs are mana and tapping its own source be used in response when the
source is dying anyway: `dyingAnyway` above zero, or an activated
ability on the stack whose row declares a sweep that takes it
(Nevinyrral's Disk, which `dyingAnyway` does not read). Such a row no
longer waits for the stack (ADR 0142 decision 6's declared `value`
rule), and `decideGeneral` takes it at the leftover bar, as it takes a
sacrifice of what the bot is losing anyway (ADR 0126 §7). Off, as the
arena's `heuristic-doomedtapwaits`, the bot passed with its own Disk on
the stack and Leyline Dowser's dig on offer, and the Disk destroyed the
Dowser unused (`judged-d01c09d9-1514-s3`). With it that window passes and
leaves `known-misses.txt`; no other position changes: 1353 of 1559.
`TestADoomedTapRowIsUsedBeforeTheWipe` pins the window with the switch on
and off, and its guard: with the Disk's activation gone from the stack,
the row waits as before.

| measurement | seeds | games | result |
|---|---|---|---|
| head to head against `heuristic-doomedtapwaits`, two tables with sweepers and tap rows (otc-quick-draw, esper-control, izzet-spellslinger, mono-blue-artifacts; otc-quick-draw, azorius-counters, m3c-tricky-terrain, orzhov-aristocrats), both seatings, rotated | 474000–474015, 474100–474115 | 64 | 32 / 64, 50.0% (38.1–61.9), Elo +0; pairs 0 / 0 / 32 split |
| `boteval strength --tables precon` against the pin, with both judged30 switches | 473600–473603 | 48 | 21 / 48, 43.8% (30.7–57.7), Elo −44; pairs 1 / 4 / 19 split |
| the same deals with `EquipStaysOnAttacker` alone (`--current heuristic` on judged30-1) | 473600–473603 | 48 | identical: every game the same winner on the same turn |

The games cannot tell the fix from noise: a tap row on a source the stack
is about to destroy is rare, and every head-to-head deal was won by the
same seat in both seatings. The change is kept because it removes a
clearly wrong decision with no regression in the suite or the games.
