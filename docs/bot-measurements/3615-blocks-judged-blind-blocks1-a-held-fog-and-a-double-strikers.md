# Blocks, judged blind (blocks1): a held Fog and a double striker's second hit (#3615, S75)

**Games.** 240 all-heuristic four-seat games on develop `2fa3864fc`
(roll-up 22), 20 lineups drawn with Python's `random.Random(141000)`:
ten with two curated or wide decks and two precons from different sets,
five with three and one, five with one and three. Table *t* played 12
games at seeds 141000 + 100·*t* + *g*, `boteval arena --rotate
--lockstep --block-grace 0`, turn budget 60, decision logs on, decks
from the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened. 0 stalls. They held 2,065 block declarations, 1,254 with a
block in them.

**Judged.** 12 declarations per table (240), at most two per game,
weighted towards several attackers or blockers, an attack worth 40% of
the bot's life, a commander attacking, and deathtouch, first strike or
double strike in the combat. Ten blind judges each saw 24 sheets (the
board with seats renamed, life, commander damage, poison, hands, the
last 25 log lines, the oracle text in view, and which creature can block
which attacker) and named the best whole declaration. A second reviewer
re-derived every clear disagreement with both declarations shown in
random order.

| | windows | the bot agrees | misses after review |
|---|---:|---:|---:|
| clear | 114 | 87 | 16 |
| arguable | 73 | (accepted) | 0 |
| trivial | 53 | (accepted) | 0 |
| **all** | **240** | **224 (93%, 89–96)** | **16 (6.7%, 4.1–10.6)** |

Eleven clear disagreements the review called close. The 16 misses by
cause: a held Fog (3, fixed here), a double striker counted once (1,
fixed here), a planeswalker left undefended (2, #7139), the costlier
blocker chosen (3, #7140), what a card does beyond its body (4, #7141),
toxic poison and a kill with nothing to spare (2, #7142), and no chump of
12 at 34 (1, the kind #6791 tracks).

**The changes.** `Config.BlockHeldFog` (`block_fog.go`) and
`Config.BlockDoubleStrike` (`block_double_strike.go`); the rules are in
[bot.md](../bot.md#no-chump-under-a-held-fog-3615-blocks1-s75). Four
strength positions, each failing on develop and passing with the change:
`judged-84297617-2894-s2`, `judged-f372d3b3-1994-s2` and
`judged-3fae0bef-2446-s1` (Riot Control held; tagged `held-fog`), and
`judged-02f1bdf9-1326-s3` (Aurelia's double strike; `double-strike`).
On develop `42a4048f4` the suite goes from 1016 to 1020 of 1147, with
no other position changed; the pin passes 479. `block_fog_test.go` and
`block_double_strike_test.go` fail with their switch off.

| run | tables | seeds | games | result | deals won both seatings |
|---|---|---|---:|---|---|
| head to head against `heuristic-chumpunderfog` | precon BLC, wide E, and the audit's tables 10 and 14 (each holds Riot Control or Fog) | 143000–143025 | 208 | 104 / 104, 50.0% (43.3–56.7), Elo +0 | 0 / 0, 104 split |
| head to head against `heuristic-blockonehit` | the four tables below, each with boros-voltron (Aurelia) | 143100–143125 | 208 | 103 / 105, 49.5% (42.8–56.3), Elo −3 | 0 / 1, 103 split |
| `boteval strength --seeds 12` against the pin, with both | curated | 143200–143211 | 72 | 45 / 27, 62.5% (51.0–72.8), Elo +89 | 13 / 4, 19 split |
| the same, develop `2fa3864fc` | curated | 143200–143211 | 72 | 44 / 28, 61.1% (49.6–71.5), Elo +79 | 13 / 5, 18 split |

The double strike tables were curated 2, the audit's table 8, table 15,
and mono-red-aggro, boros-voltron, dsc-death-toll, selesnya-tokens.
Against the pin, 71 of 72 games have the same winner on both builds;
the flip (seed 143207, second seating) went to the change. Neither
window is common enough for the games to tell. The changes are kept
because they remove clearly wrong decisions, with no regression in the
games or the suite.
