# Judged positions, judged32 (#3615, S75)

judged30's method on develop `f10d211c9` (roll-up 37). 240 all-heuristic
four-seat games on 20 new lineups shaped like judged30's (ten of two
curated or wide decks and two precons from different sets, five of three
and one, five of one and three), drawn with Python's
`random.Random(610000)` and checked against the lineups listed on #6980
and this file. Table *t* (1–20) played 12 games at seeds 610000 +
100·*t* + *g*, *g* = 0–11 (`--rotate --lockstep --block-grace 0`, turn
budget 60, escalated decision logs, decks from the `work/s82-cards` dump
with its 35 `reversible_card` printings flattened to their front face and
its art-series rows dropped). No earlier round, judged31's 680000 + …
included, used these seeds. Two games ran past the 30-minute wall and
were stopped: seed 611506 (table 15: gruul-counters, mardu-vampires,
m3c-graveyard-overdrive, mono-green-stompy), where Mycoloth and
Primordial Hydra filled the board until the decision log hit its 256 MiB
cap, and seed 611802 (table 18: blc-squirreled-away, mkc-deadly-disguise,
selesnya-tokens, dsc-miracle-worker), which made no move after a combat
damage assignment for 29 minutes. The rest of those two tables (611507–
611511, 611803–611811) was played as a second run, so 238 games were
decided and 0 drawn.

The sample is judged30's: windows with two or more distinct non-mana
moves and no two moves sharing a label, ×4 for a seat that lost, ×3 for
rounds 4–10, ×1.5 for three or more non-mana moves, at most one window
per game and kind, and a quota per table of 5 target, 3 activate, 2
cast, 2 block, 2 attack, 1 pass/hold, 1 choice and, on odd tables, 1
land drop (each table sampled with `random.Random(610022 + t)`). Trigger
orders and commander returns are left out. That is 330 windows, 302 from
seats that lost. Eleven blind passes judged the sheets (two tables each,
tables 15 and 18 one each). Three second reviews re-derived the 32 clear
windows the bot got wrong, with its move shown and the log of the rest
of the turn: 23 kept, 5 arguable, 4 where the judge was wrong (three
double blocks the judge read as single blocks, which killed Brightcap
Badger, Hakbal and Teysa Karlov, and Lightning Greaves left on a
face-down creature that then attacked with its haste). For a kept miss
the accepted moves are the judge's and the reviewer's together. `suite
run` reproduced the in-game pick on every clear window.

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees | judged31 misses | judged30 misses | judged29 misses | judged28 misses |
|---|---:|---|---:|---|---:|---:|---:|---:|
| cast | 40 (21, 0) | 38 (95%, 83–99) | 2 (5%) | 35 (88%) | 18% | 2% | 2% | 10% |
| activate | 60 (14, 10) | 52 (87%, 76–93) | 8 (13%) | 50 (83%) | 7% | 3% | 2% | 5% |
| target | 100 (37, 26) | 92 (92%, 85–96) | 8 (8%) | 85 (85%) | 8% | 6% | 10% | 6% |
| block | 40 (21, 1) | 40 (100%, 91–100) | 0 (0%) | 40 (100%) | 0% | 0% | 8% | 5% |
| attack | 40 (22, 1) | 37 (92%, 80–97) | 3 (8%) | 36 (90%) | 5% | 2% | 2% | 10% |
| pass / hold | 20 (2, 2) | 20 (100%, 84–100) | 0 (0%) | 14 (70%) | 5% | 0% | 5% | 0% |
| choice | 20 (10, 3) | 18 (90%, 70–97) | 2 (10%) | 17 (85%) | 0% | 5% | 0% | 10% |
| land | 10 (3, 1) | 10 (100%, 72–100) | 0 (0%) | 9 (90%) | 10% | 0% | 10% | 0% |
| **all** | **330 (130, 44)** | **307 (93%, 90–95)** | **23 (7.0%, 5–10)** | **286 (87%)** | 7.0% (5–10) | 3.3% (2–6) | 5.5% (3–8) | 6.4% (4–10) |

The arguable count holds the 121 windows the blind passes called
arguable and the 9 clear ones the review set aside. The overall rate,
7.0% (5–10), is judged31's exactly and inside the intervals of judged28,
judged29 and judged30's upper end, so the round cannot be told from
them. Activations are the highest kind (8 of 23 misses: Skullclamp left
unused or on the wrong host, Karn's +1, a planeswalker minus that left
the walker dead to a ping). 22 of the 23 misses are shared with the pin,
which agrees on 87% of windows, so today's lead is 21 windows. Four
classes are new: #7328 and #7329 (fixed below), #7331 (three surveils
that kept weak cards on top) and #7332 (two attackers not split onto a
planeswalker one blocker could not save). The other misses are windows
on #7146 (3), #7242 (3), #6764, #7150, #7284 and #7316, and six single
windows on #3615: Charismatic Conqueror's tap paid with a summoning-sick
6/6 reach blocker, Devilish Valet cast over Starstorm for X = 1 at Thalia
and a tapped Mother of Runes, Phyrexian Reclamation on a creature Mirko
returns for free, Ugin, the Ineffable's −3 at a 1/3 that left it on 1
loyalty, Wolfwillow Haven sacrificed for a Wolf over the mana for
Counterspell, and Sifter of Skulls held home from an open seat.

**In the suite.** 53 more `judged` positions, tagged by kind with a third
tag for the reviewer's cause, `pin-miss` or `agree`: the 23 misses, with
the bot's move as a reject (each has a `known-misses.txt` line until a
fix below removes it), the 22 clear windows only the pin misses, and one
agreement per kind. The whole suite is 1758 positions: on develop
`9f9f2949a` (roll-up 40) plus the positions, today's heuristic passes 1480
and the pin 588.

## Karn's +1 kills only a mana value 0 artifact (#7328)

`Config.PriceManaValueAnimate` (`mv_animate.go`) prices the pick of the
bot's own ability that makes "target noncreature artifact [become] an
artifact creature with power and toughness each equal to its mana value"
(Karn, the Great Creator's +1, Xenic Poltergeist) by what that does. An
opponent's artifact of mana value 0 dies as a 0/0 and keeps the removal
price; any other opponent's pick is a body handed to them, priced
`manaValueAnimateGift` (0.1) below no pick. Off, as the arena's
`heuristic-mvanimateflat`, the row declared no purpose and its pick was
priced as removal: the +1 went at an opponent's Sol Ring (+2.22) over the
Everflowing Chalice and Silverbluff Bridge it kills (+1.70)
(`judged-00355b0a-1595-s0`), and at an Arcane Signet over no target
(`judged-c081e0eb-886-s0`). With it both windows pass, and so does
`judged-bdfc1feb-1709-s3` (the +1 with no target, an older known miss):
1483 of 1758, no other position changes.
`TestKarnPlusOneKillsAManaValueZeroArtifact` pins the first window with
the switch on and off, and `TestKarnPlusOneTakesNoTargetOverAnOpponentsRock`
the second.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-mvanimateflat`, two tables with Karn, the Great Creator (atraxa-superfriends, blc-peace-offering, mono-blue-artifacts, otc-quick-draw; blc-family-matters, blc-animated-army, mono-blue-artifacts, esper-control), both seatings, rotated | 615000–615015, 615100–615115 | 64 | 32 / 64, 50.0% (38.1–61.9), Elo +0; pairs 1 / 1 / 30 split |
| `boteval strength --tables precon` against the pin, with both judged32 switches (`feat/bot-r11-judged32-2`) | 617600–617603 | 48 | 34 / 48, 70.8% (56.8–81.8), Elo +154; pairs 12 / 2 / 10 split |
| the same deals on develop | 617600–617603 | 48 | 33 / 48, 68.8% (54.7–80.1), Elo +137; pairs 11 / 2 / 11 split. 45 games are identical, two have the same winner on another turn, and one flips to today's heuristic |

The games cannot tell the fix from noise: the +1 is one activation among
many, and nearly every deal split. The change is kept because it removes
a clearly wrong decision with no regression in the suite or the games.

## A Walking Ballista put from hand enters as a 0/0 (#7329)

`Config.PutSeesZeroBody` (`puts.go`) prices a creature card put from hand
onto the battlefield whose body is all X counters (printed toughness 0
and an {X} in its cost: Walking Ballista, Hangarback Walker) at minus
what keeping it is worth: put, not cast, it enters with X = 0 and dies at
once. It reuses `exile_put.go`'s `entersDeadWithoutX`, which already read
this for Winter's put. Off, as the arena's `heuristic-putzerobody`, the
put was priced as the card's cast at X = 0: Kodama of the East Tree put
Walking Ballista (+6.30) over Prairie Stream (+5.18) and over nothing
(+4.05) (`judged-efde2bcc-1483-s0`). With it that window passes and
leaves `known-misses.txt`; no other position changes: 1484 of 1758.
`TestKodamaPutsTheLandOverAZeroBodyBallista` pins the window with the
switch on and off, and `TestKodamaPutsNothingOverALoneBallista` keeps the
card when it is the only offer.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-putzerobody`, two tables with Kodama of the East Tree and creatures whose body is X counters (blc-peace-offering, blc-animated-army, gruul-counters, mono-blue-artifacts; blc-squirreled-away, blc-peace-offering, simic-ramp, mono-blue-artifacts), both seatings, rotated | 616000–616015, 616100–616115 | 64 | 33 / 64, 51.6% (39.6–63.4), Elo +11; pairs 1 / 0 / 31 split |
| `boteval strength --tables precon` against the pin, with both judged32 switches (`feat/bot-r11-judged32-2`) | 617600–617603 | 48 | 34 / 48, 70.8% (56.8–81.8), Elo +154; pairs 12 / 2 / 10 split |
| the same deals on develop | 617600–617603 | 48 | 33 / 48, 68.8% (54.7–80.1), Elo +137; pairs 11 / 2 / 11 split. 45 games are identical, two have the same winner on another turn, and one flips to today's heuristic |

The games cannot tell the fix from noise: a free put from hand is rare,
and nearly every deal split. The change is kept because it removes a
clearly wrong decision with no regression in the suite or the games.
