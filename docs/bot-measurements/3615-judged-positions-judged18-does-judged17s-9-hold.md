# Judged positions, judged18: does judged17's 9% hold? (#3615, S75)

judged17's method on develop `ae5257a38` (roll-up 18), with fresh games
and a sample weighted towards target picks and activated abilities.
240 all-heuristic four-seat games on 20 new lineups: ten of two curated or
wide decks and two precons from different sets, five of three curated or
wide decks and one precon, and five of one curated or wide deck and three
precons, drawn with Python's `random.Random(122000)` and checked against
every judged17 lineup. Table *t* (1–20) played 12 games at seeds 122000 +
100·*t* + *g*, *g* = 0–11 (`--rotate --lockstep --block-grace 0`, turn
budget 60, escalated decision logs, decks from the `work/s82-cards` dump
with its 35 `reversible_card` printings flattened). 0 stalls, 0 draws,
median game 11 rounds.

Each table gave 16–17 windows with two or more distinct non-mana moves
and no two moves sharing a label, weighted as judged17 did (×4 a seat that
lost, ×3 rounds 4–10, ×1.5 three or more non-mana moves, at most one window
per game and kind). The quota per table was 5 target (a `pick_target`
prompt), 3 activate, 2 cast, 2 block, 2 attack, 1 pass/hold, 1 choice and,
on odd tables, 1 land drop: 330 windows, 291 from seats that lost. Twenty
blind passes judged the sheets (judged17's sheet). The 48 clear windows the
bot got wrong were re-derived by seven second reviews with the bot's move
shown: 38 kept, 9 arguable, 1 where the first judge was wrong. Five kept
windows the reviewer called close were then marked arguable, which left
33. The in-game pick matched `suite run` on every window `suite run`
accepts (293; the other 37 accept every legal move).

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees | judged17 misses |
|---|---:|---|---:|---|---:|
| cast | 40 (21, 0) | 35 (88%, 74–95) | 5 (12%) | 31 (78%) | 8% |
| activate | 60 (21, 8) | 58 (97%, 89–99) | 2 (3%) | 57 (95%) | 8% |
| target | 100 (55, 7) | 85 (85%, 77–91) | 15 (15%) | 64 (64%) | 25% |
| block | 40 (17, 1) | 38 (95%, 83–99) | 2 (5%) | 31 (78%) | 5% |
| attack | 40 (24, 1) | 38 (95%, 83–99) | 2 (5%) | 32 (80%) | 2% |
| pass / hold | 20 (6, 2) | 18 (90%, 70–97) | 2 (10%) | 14 (70%) | 3% |
| choice | 20 (4, 5) | 16 (80%, 58–92) | 4 (20%) | 16 (80%) | 5% |
| land | 10 (4, 2) | 9 (90%, 60–98) | 1 (10%) | 7 (70%) | 0% |
| **all** | **330 (152, 26)** | **297 (90%, 86–93)** | **33 (10%, 7–14)** | **252 (76%)** | 9% (6–13) |

Reweighted to judged17's mix of kinds, the miss rate is 9.6%, so
judged17's 9% holds on new games. Target picks are still the weakest
large kind, at 15% (9–23) against judged17's 25%. 29 of the 33 misses are
shared with the pin. Three new issues: #7118 (Coercive Recruiter's threaten
priced as removal), #7119 (a replacement accepted that is worse than what
it replaces: a free cast at X = 0, a dredge with lands in hand, a Mimic Vat
downgrade) and #7120 (free activations left unused before the bot's own
untap). The other misses are windows on #6699, #7085, #6719, #6724, #7099,
#6765 and #7098, and eleven single windows on #3615.

**In the suite.** 90 more `judged` positions, tagged by kind with a third
tag for the reviewer's mistake class, `pin-miss` or `agree`: the 33
disagreements, with the bot's move as a reject (32 have a line in
`known-misses.txt`; the Cazur window passes, see below), the 49
windows only the pin misses, and one agreement per kind. The judged area
grows from 778 to 868 positions, of which today's heuristic passes 708 on
develop `2fa3864fc` (roll-up 22). The whole suite is 1233 positions
(today 1073, pin 489), and every position already on develop passes or
misses as before. One of the 49, `judged-11908ba4-1450-s3`, is a miss
since roll-up 20: `rockBeforeHold` (#7061) casts Orzhov Signet in place
of the pass the judge wanted, because nothing prices Teval's life loss
per cast at 8 life. It has a `known-misses.txt` line naming #7061.

## Partner with tutors (#7098)

judged18 found the enters trigger of partner with [name] (CR 702.124j,
"target player may put [name] into their hand from their library")
going to an opponent, who has no copy of the partner: Cazur, Kamber and
Laurine, 25 of 25 picks in these 240 games. picks1 (above) fixed it in
the catalog: the shared partner with target player is now declared
`Beneficial`, which both policies read, so judged18's own switch for it
was dropped before it merged. `judged-10b6e843-1349-s2` passes with it.
