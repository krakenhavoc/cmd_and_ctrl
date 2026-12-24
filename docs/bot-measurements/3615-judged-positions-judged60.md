# Judged positions, judged60 (#3615, S75)

judged46's method, with one difference noted below, on develop `bb5e82b69`
(roll-up 67 plus the owner's PRs). 32 all-heuristic four-seat games on 4
new lineups of four precons from four different Commander sets, drawn with
Python's `random.Random(8060000)`. Table *t* (1–4) played 8 games at seeds
8060000 + 100·*t* + *g*, *g* = 0–7 (`--rotate --lockstep --block-grace 0
--decision-log --decision-log-mode all`, turn budget 60, `GOMAXPROCS=1`).
Decks come from the `work/s82-cards` dump, with its 35 `reversible_card`
printings flattened to their front face and its art-series rows dropped.
0 stalls, 0 draws. The decision log hit its record cap in each game, so
some windows were dropped before sampling.

| table | decks |
|---|---|
| T1 | dsc-miracle-worker, m3c-creative-energy, lcc-ahoy-mateys, otc-quick-draw |
| T2 | otc-desert-bloom, dsc-miracle-worker, lcc-veloci-ramp-tor, m3c-tricky-terrain |
| T3 | m3c-creative-energy, otc-grand-larceny, blc-squirreled-away, dsc-death-toll |
| T4 | blc-animated-army, mkc-deep-clue-sea, otc-quick-draw, dsc-jump-scare |

**The sample.** judged46's weights and quota, drawn with
`random.Random(8060022 + t)`: 66 windows. A window qualifies with two or
more distinct non-mana moves. The weights are ×4 for a seat that lost and
×1.5 for three or more non-mana moves, with at most one window per game
and kind. Mulligans and trigger orders are left out. **The difference:**
the sampler read the decision record's `turn` (the round) as a game turn,
so the ×3 weight for rounds 4–10 was applied to almost no window. The
sample is still seeded and reproducible, but it under-weights the middle
game compared with judged46.

**The judging.** There were four blind passes, one per table. A sheet held
the board, the seat's hand, graveyards, commander damage, the last 30 log
lines, the moves and the oracle text of every card in view, and not the
bot's pick. Each clear disagreement was then reviewed against the rest of
the turn.

- **Result:** 29 clear, 31 arguable, 6 trivial. There are **4 misses: 6.1%
  of all windows (Wilson 2.4–14.6), and 4 of 29 clear windows (13.8%,
  5.5–30.6).**
- **The review dropped 4 of the 8 blind clear disagreements:**
  - `judged-c6c81410-1158-s0` was a sheet-tool error. The window was
    absorbed by Layer A, and the bot did pass as the judge wanted.
  - `judged-a42f5526-1517-s2` was the judge's error: Pyrogoyf's other trigger
    in the same batch had already killed Hazel of the Rootbloom.
  - `judged-c6c81410-1293-s0`, now arguable: Arvinox was cast before the land
    drop, and the land was played after it with nothing lost.
  - `judged-9255e5cd-2771-s3`, now arguable: Arch of Orazca drew a card over
    two Thassa activations, and the all-in swing still killed heuristic2 that
    turn.

| window | kind | seed, table, round (deck) | issue |
|---|---|---|---|
| `judged-9255e5cd-239-s2` | cast | 8060105, T1, round 2 (m3c-creative-energy) | #7894 (fixed on `feat/bot-r11-judged60-1`) |
| `judged-de7e1a83-1994-s3` | target | 8060100, T1, round 12 (otc-quick-draw) | #7895 (fixed on `feat/bot-r11-judged60-2`) |
| `judged-53bb5a74-495-s2` | target | 8060107, T1, round 4 (otc-quick-draw) | #7896 (filed, tier 3) |
| `judged-49082b5f-2011-s0` | pass | 8060200, T2, round 10 (otc-desert-bloom) | evidence on #7879 |

- #7894 is new. Reality Shift at a 1/1 Pteramander on turn 2 handed over a
  2/2: `returnValue` never read a face-down return. On today's develop
  (#7743's removal hold) the frozen window already passes without the
  switch.
- #7895 is new. Arcane Bombardment declared no purpose, so the bot held
  Ponder with six instants and sorceries in its graveyard at 9 life. In the
  same window, Winged Boots was moved twice (evidence on #7864).
- #7896 is new. Tapping Kaza, Roil Chaser would have made Embrace the
  Unknown castable. The move list offers only what the mana pays for now,
  so the plan never sees it.
- The Heaven // Earth pass fits #7879's cause, which is claimed: Heaven
  was offered 55 times and cast 0 times in that game.

**Also scanned:** every decision reason in the 32 games for an unrecognised
choice. The only one was Phenomenon Investigators' Believe or Doubt, 6 of 6
taken as the first mode (evidence on #6764).

**In the suite.** judged60 adds the two fixed misses as `judged`
positions: `judged-9255e5cd-239-s2` on `feat/bot-r11-judged60-1` and
`judged-de7e1a83-1994-s3` on `feat/bot-r11-judged60-2`. The second is a
known miss on its frozen view, which predates Bombardment's
`cast_payoff`.
