# Judged positions, judged62 (#3615, S75)

judged46's method on develop `5cd172783` (#7844). 24 all-heuristic
four-seat games on 3 new lineups of four precons from four different
Commander sets, chosen from the decks the measurement docs name least.
Table *t* (1–3) played 8 games at seeds 6262000 + 100·*t* + *g*, *g* = 0–7
(`--rotate --lockstep --block-grace 0 --decision-log --decision-log-mode
all`, turn budget 40, `GOMAXPROCS=1`). Decks come from the `work/s82-cards`
dump, with its 35 `reversible_card` printings flattened to their front face
and its art-series rows dropped. 0 stalls, 0 draws.

| table | decks |
|---|---|
| T1 | dsc-endless-punishment, lcc-blood-rites, otc-most-wanted, blc-family-matters |
| T2 | otc-desert-bloom, lcc-explorers-of-the-deep, mkc-blame-game, m3c-eldrazi-incursion |
| T3 | blc-peace-offering, otc-grand-larceny, mkc-deadly-disguise, lcc-ahoy-mateys |

**The sample.** judged46's weights and quota, drawn with
`random.Random(6262022 + t)`: 50 windows. A window qualifies with two or
more distinct non-mana moves. The weights are ×4 for a seat that lost, ×3
for rounds 4–10 (the log's round) and ×1.5 for three or more non-mana
moves, with at most one window per game and kind. Mulligans and trigger
orders are left out.

**The judging.** There were three blind passes, one per table. A sheet held
the board, the seat's hand, graveyards, commander damage, the last 30 log
lines, the moves without mana taps, and the oracle text of every card in
view. It did not show the bot's pick. Each disagreement was then reviewed
against the log of the rest of the turn.

- **Result:** 18 clear windows, 32 arguable. There are **5 misses: 10.0%
  of all windows (Wilson 4.3–21.4), and the bot agreed on 13 of 18 clear
  windows (72.2%, 49.1–87.5).**
- **The review:**
  - It kept 4 of the 6 blind clear disagreements.
  - It dropped one block window: a gang block, of which the sheet showed only the first blocker. The bot's whole block was the judge's line.
  - It dropped the Tocasia's Dig Site surveil (judge error: the bot's mana untaps before the opponent's combat Take the Bait needs).
  - It moved one arguable window to a clear miss (`judged-7d858831-1571-s3`).

| window | kind | seed, table, round (deck) | issue |
|---|---|---|---|
| `judged-7d858831-1571-s3` | target | 6262304, T3, round 10 (lcc-ahoy-mateys) | #7938 (fixed on `feat/bot-r11-judged62-1`) |
| `judged-3781c5f8-1535-s0` | target | 6262206, T2, round 9 (mkc-blame-game) | #7939 (filed, known miss) |
| `judged-33585cfa-887-s1` | activate | 6262302, T3, round 6 (lcc-ahoy-mateys) | evidence on #7872 (claimed) |
| `judged-e5193536-484-s3` | activate | 6262307, T3, round 4 (blc-peace-offering) | evidence on #7872 (claimed) |
| `judged-3017aefc-1425-s2` | target | 6262306, T3, round 7 (blc-peace-offering) | evidence on #6770 (claimed) |

- #7938 is new. With Gemcutter Buccaneer out and every land tapped, the
  bot moved a tapped Treasure onto Admiral Brass by sacrificing the
  Treasure already on it. 10 of the round's 23 Treasure equips went this
  way.
- #7939 is new. Immortal Obligation was cast with one opponent left, so
  the returned creature can't attack anyone. The card declares only
  `answers: value`, so it is +0.40 on every target.
- The Mind Stone draw over Stonybrook Banneret and the Wolfwillow Haven
  sacrifice for a 2/2 fit #7872, which is claimed. The round counted 11
  Commander's Sphere, 5 Mind Stone and 4 Wolfwillow Haven sacrifices in 24
  games.
- The Broodship station that tapped the mana Counterspell needed fits
  #6770.

**Also scanned:** every card offered 15 or more times and never taken.
Aetherworks Marvel was offered 34 times and activated 0 times, at −1.30
in every window. That is filed as #7941 and fixed on
`feat/bot-r11-judged62-2`. The 32 "unrecognised choice" windows (cascade,
discover, Bismuth Mindrender, New Blood) had no clear miss.

**In the suite.** judged62 adds 8 `judged` positions on
`feat/bot-r11-judged62-1`: the two filed misses and six agreements (a
Deadly Dispute in response to Fumigate, Back in Town for X=2, a crew for
lethal, Avenger of Zendikar, a block to survive and an attack for the
kill). `judged-3781c5f8-1535-s0` is a known miss until #7939 is built.

**Not done this round:** the pin's agreement on the clear windows wasn't
measured.
