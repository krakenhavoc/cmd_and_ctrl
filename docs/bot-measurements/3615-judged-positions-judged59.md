# Judged positions, judged59 (#3615, S75)

32 all-heuristic four-seat precon games on develop `f3af525c1` (roll-up 66):
four lineups of four precons, each from a different Commander set, drawn with
Python's `random.Random(7990000)`. Table *t* (1–4) played 8 games at seeds
7990000 + 100·*t* + *g*, *g* = 0–7 (`--rotate --lockstep --block-grace 0
--decision-log --decision-log-mode all`, turn budget 60, `GOMAXPROCS=1`).
Decks come from the `work/s82-cards` dump, with its 35 `reversible_card`
printings flattened to their front face and its art-series rows dropped. 0
stalls.

| table | decks |
|---|---|
| T1 | m3c-eldrazi-incursion, otc-most-wanted, blc-peace-offering, dsc-death-toll |
| T2 | blc-family-matters, mkc-revenant-recon, otc-grand-larceny, m3c-eldrazi-incursion |
| T3 | m3c-tricky-terrain, mkc-deadly-disguise, lcc-blood-rites, blc-peace-offering |
| T4 | dsc-jump-scare, lcc-explorers-of-the-deep, otc-desert-bloom, m3c-graveyard-overdrive |

**The sample.** A Layer B window with two or more distinct non-mana moves, at
most one per game and kind, weighted ×3 for rounds 4–10 and ×1.5 for three or
more non-pass moves (`random.Random(7990022)`): 30 windows per table, 120 in
all, each with the board, hand, stack, the last log lines, the moves with the
heuristic's prices and the oracle text in view. Four blind passes judged them,
one per table: 12 clear, 12 arguable, 96 fine.

**The second review** re-derived the 12 clear calls against the rest of the
turn and kept 6. Two were the judge's error, because the sheet didn't show
blocks declared in earlier windows. Ayara already blocked Ms. Bumbleflower, so
the gang block did kill her. A Spirit and Gwaihir had already chumped the two
fliers. Four could go either way:
- no double block at 40 life to trade Giada for a menace Bismuth Mindrender;
- no 3/3 thrown in front of a trampling 5/3 token after a triple block on
  Titania;
- Ugin's −3 at Genesis Hydra over Fallen Shinobi;
- Murmuration over holding Riot Control's mana at 10 life.

| window | kind | seed, table, round (deck) | issue |
|---|---|---|---|
| `judged-a4ea04c8-1580-s2` | activate | 7990401, T4, round 9 (lcc-explorers-of-the-deep) | #7848, fixed |
| `judged-86748a3c-1810-s3` | activate | 7990305, T3, round 9 (lcc-blood-rites) | #7853, fixed |
| `judged-de7c7c3f-2062-s1` | activate (log scan) | 7990303, T3, round 10 (lcc-blood-rites) | #7853, fixed |
| `judged-62fa583e-1706-s2` | cast | 7990307, T3, round 11 (blc-peace-offering) | #7854, open |
| `judged-87d7bae7-1325-s0` | activate | 7990300, T3, round 8 (m3c-tricky-terrain) | #7855, open; tap at a tapped creature on #7627 |
| `judged-2c44be2b-1374-s0` | activate | 7990203, T2, round 8 (mkc-revenant-recon) | evidence on #7655 (Nevinyrral's Disk at 42 life, the leader) |
| `judged-4f30eeeb-2682-s0` | special action | 7990202, T2 (mkc-deadly-disguise) | not filed: a manifested Thoughtbound Phantasm turned face up into defender, small |

A scan of every chosen move against its top-priced candidate found #7848's
shape 20 times with an empty stack: Thassa (6), Captivating Crew (12) and
Deepfathom Skulker (2). The scan for "unrecognised choice" found The Night of
the Doctor's counter pick (#7834, already filed) and New Blood's creature type.
