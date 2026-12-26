# Judged positions, judged88 (#3615, S75)

judged80's method on develop `c34b051fa` (roll-up 107), with the sample
held to the **early game**: rounds 1–4, mulligans included. 24
all-heuristic four-seat games on 3 new lineups of four precons, each from
four different Commander sets, with no deck on two tables. Table *t*
(1–3) played 8 games at seeds 8898000 + 100·*t* + *g*, *g* = 0–7
(`--rotate --lockstep --block-grace 0 --decision-log --decision-log-mode
all --oracle-text`, turn budget 40, `GOMAXPROCS=1`). judged84–87 used
8484xxx, 8585xxx, 8696xxx and 8787xxx, and data88 used 8888xxx; no round
used these seeds. Decks come from the `work/s82-cards` dump, with its 35
`reversible_card` printings flattened to their front face and its 2,411
art-series rows dropped. All twelve decks loaded on develop with no local
patch. There were 0 stalls and 0 draws, and games ran 10 to 21 rounds,
median 12. One T3 decision log hit the 256 MiB cap in round 6, after
the pool's rounds.

| table | decks |
|---|---|
| T1 | blc-squirreled-away, lcc-blood-rites, m3c-creative-energy, otc-most-wanted |
| T2 | dsc-death-toll, mkc-deep-clue-sea, lcc-ahoy-mateys, m3c-graveyard-overdrive |
| T3 | otc-quick-draw, blc-peace-offering, dsc-jump-scare, mkc-revenant-recon |

**The sample.** Only rounds 1–4 were in the pool. The quota per table was
3 mulligan, 4 land drop (two or more distinct lands on offer), 5 cast, 1
activate, 1 attack and 1 block, drawn with `random.Random(8898022 + t)`.
Each game gives at most one window of each kind. A window qualifies when
it offers two or more distinct non-mana moves. The 1-window `target`
quota found no candidate, so each table has 15 windows, 45 in all.

**The judging.** Each table had one blind pass. Each sheet held the board
(tapped, P/T, summoning sickness), the command zones and graveyards, the
deciding seat's hand with Oracle text from the dump, the last 20 log
lines and the moves. It did not show the bot's pick. Each disagreement
was then reviewed against the decision log and the rest of the game.

- **Result:** 27 clear windows, 16 arguable and 2 trivial. **1 miss: 2.2%
  of all windows (Wilson 0.4–11.6). The bot agreed on 26 of 27 clear
  windows (96.3%, 81.7–99.3).** The blind passes had 28 clear windows and
  2 disagreements on them.
- **The review** made one blind call arguable. In `T2-09` (seed 8898200,
  round 4, dsc-death-toll) the seat passed with Rampant Growth in hand to
  hold Withering Torment (+1.85 held, +0.80 for the ramp). That's #8348's
  turn-2 ramp-or-hold question, which waits on an owner decision, so it
  isn't counted here.
- **Mulligans** (9 windows, plus all 129 opening decisions read off the
  logs): no clear miss. Every one-land and no-land seven was sent back.
  The only one-land keep was a five-card hand after three mulligans, with
  Rampant Growth (seed 8898201, S0, "out of mulligans"). The loosest
  seven was a two-lander with nothing castable before four mana, after
  the free mulligan (seed 8898302, S0). That's arguable at seven cards.
- **Land drops** (12 windows, plus every drop in rounds 1–4 scanned for
  tapped/untapped order): none missed with a land in hand. Two Simic
  Growth Chamber holds on turn 1 are right, since it would return itself.
  One Temple of Enlightenment over a Plains (8898306, round 3) is
  `land_two_turns.go`'s deliberate order, with the same mana over two
  turns. The one miss is below.
- **Ramp:** every rock or ramp spell offered in rounds 2–4 and not cast
  that turn lost to the commander on curve, another rock, or a two-turn
  plan that ends round 3 on the same board. One example is 8898101,
  round 2: Trailtracker Scout now, then Sol Ring and Hazel next turn.

| window | kind | seed, table, round | issue |
|---|---|---|---|
| `judged-8c347a60-211-s1` (`T2-05`) | land | 8898200, T2, round 2 (mkc-deep-clue-sea) | #8436 (fixed) |

- **#8436:** with an Island out and nothing castable, the seat played a
  second Island (+8.07) over Forest and Plains (+8.05). The colour
  tie-break read Tezzeret's {U}{U} over one source as more demand than
  one green or white pip over none. Round 3 then had no white source, so
  Morska, Undersea Sleuth {G}{W}{U} wasn't cast on curve. Behind
  `Config.LandDropNextTurnCasts` (`land_next_turn.go`), untapped land
  drops from hand at the same price this turn are scored by #6765's
  two-turn spend search. Each land is played now, with the best other
  land in hand next turn. A land takes +0.21 when no other choice beats
  it and one scores worse: first by the commander's turn, then by the
  mana value spent. That's over the colour tie-break's 0.20 cap and under
  every +0.25 sequencing price. The Forest is played.

**Measured** (branch `feat/bot-r11-judged88-1`, #8436). Head to head is
two seats on against two with `heuristic-without:LandDropNextTurnCasts`,
both seatings, on the same seeded deals (`--rotate --lockstep
--block-grace 0`, turn budget 40, `GOMAXPROCS=1`, `--oracle-text`).

| measurement | result |
|---|---|
| table A (T2's lineup), seeds 8436000–015 | on 16 / 32, 50.0% (Wilson 33.6–66.4) |
| table B (mkc-deep-clue-sea, dsc-jump-scare, otc-quick-draw, blc-peace-offering), seeds 8436100–115 | on 16 / 32, 50.0% (33.6–66.4) |
| all | on 32 / 64, 50.0% (38.1–61.9). The same policy won both seatings on 0 deals for either side. The same deck won both seatings on all 32 deals, and 30 ended on the same turn. 0 stalls |
| `boteval strength --seeds 4` against the pin `7f9090ce8b6f` | 15 / 24, 62.5% (42.7–78.8), Elo +89, pairs 5 (4 / 1) and 7 split, 0 stalls: identical to develop `c34b051fa` game by game |
| strength suite | develop 2700 / 2907 with the new position missed (switch off); fix 2701 / 2907, 0 new misses |

The game results are noise, as expected for a tie-break between untapped
lands that a three-colour hand meets now and then. The fix removes a
clearly wrong decision and causes no regression.

**Files.** The `T2-05` window joins the suite's `judged` area, where it
passes. `land_next_turn_test.go` checks the window's shape: the Forest or
Plains with Morska in the command zone, the colour tie-break's Island
without a commander, and the Island with the switch off.
`TestLandChoiceSwitchesFixTheirWindows` gains a row for the switch. Its
`LandDropUnlockFirst` row now turns this switch off too, because the
two-turn search also plays the Island that casts Stonybrook Banneret
(`judged-e4d27b79-262-s2`).
