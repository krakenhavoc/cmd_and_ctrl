# Judged positions, judged85 (#3615, S75)

judged83's method on develop `f517d34bb` (roll-up 102). 24 all-heuristic
four-seat games on 3 new lineups of four precons, each from four different
Commander sets, with no deck on two tables. Table *t* (1–3) played 8 games
at seeds 8585000 + 100·*t* + *g*, *g* = 0–7 (`--rotate --lockstep
--block-grace 0 --decision-log --decision-log-mode all --oracle-text`,
turn budget 40, `GOMAXPROCS=1`). No judged73–84 round used these seeds
(judged84's would be 8484xxx). Decks come from the `work/s82-cards` dump,
with its 35 `reversible_card` printings flattened to their front face, its
2,411 art-series rows dropped and its 27 doubled `X // X` names cut. All
twelve decks loaded on develop with no local patch. There were 0 stalls and
0 draws. Games ran 8 to 20 rounds, median 12. Two T2 games' decision logs
reached the 256 MiB cap late; their later windows were not in the pool.

| table | decks |
|---|---|
| T1 | otc-most-wanted, m3c-graveyard-overdrive, blc-animated-army, mkc-deadly-disguise |
| T2 | lcc-blood-rites, dsc-miracle-worker, otc-quick-draw, mkc-deep-clue-sea |
| T3 | blc-peace-offering, lcc-veloci-ramp-tor, dsc-endless-punishment, m3c-eldrazi-incursion |

**The sample.** judged46's weights and quota, drawn with
`random.Random(8585022 + t)`: 48 windows, 16 per table (3 target, 3
activate, 4 cast, 2 block, 2 attack, 1 pass, 1 choice). A window qualifies
with two or more distinct non-mana moves that are not all passes (3299,
5958 and 3313 candidates). The weights are ×4 for a seat that lost, ×3 for
rounds 4–10 and ×1.5 for three or more non-mana moves, with at most one
window per game and kind. Mulligans, land plays, trigger orders and the
commander's zone choice are left out.

**The judging.** There were three blind passes, one per table. Each sheet
held the board (tapped, attacking, counters, summoning sickness), the
seat's hand, the command zones, graveyards and exile, commander damage, the
stack, any pending choice, the last 30 log lines, the moves without mana
taps, and the Oracle text of every card in view. It did not show the bot's
pick. Each disagreement was then reviewed against the decision log and the
rest of the game.

- **Result:** 15 clear windows, 26 arguable and 7 trivial. **2 misses:
  4.2% of all windows (Wilson 1.2–14.0). The bot agreed on 13 of 15 clear
  windows (86.7%, 62.1–96.3).** The blind passes had 20 clear windows and
  7 disagreements on them.
- **The review** made five blind calls arguable:
  - `T1-02` (seed 8585101, round 9): Spine of Ish Sah's destroy went on a
    4/5 Tarmogoyf token (+8.37) over Disa the Restless (+8.28) in a
    two-player endgame. Destroyed, Disa goes back to the command zone.
  - `T1-07` (seed 8585106, round 5): Talisman of Indulgence over Pyrogoyf.
    The seat had no black source, so Disa needs the Talisman, and the
    two-turn plan's Talisman-then-Disa line is coherent.
  - `T2-15` (seed 8585203, round 11): a Clue cracked later in the turn
    still makes Morska's second draw.
  - `T3-11` (seed 8585307, round 9): the double block kills the commander
    Ulalek, Fused Atrocity.
  - `T3-16` (seed 8585307, round 10): Deepfathom Skulker's tenth may-draw
    was declined under the library clock (#6790) on a lethal board.

| window | kind | seed, table, round | issue |
|---|---|---|---|
| `judged-764809a5-1251-s2` (`T2-06`) | activate | 8585203, T2, round 7 (mkc-deep-clue-sea) | #8389 (fixed on `-2`) |
| `judged-6d071756-338-s2` (`T3-03`) | target | 8585307, T3, round 3 (m3c-eldrazi-incursion) | #8399 (known miss) |

- **#8389:** two lands open, Tireless Tracker in hand and an Island exiled
  with Currency Converter. The bot looted for {2} (+0.60) with the
  Converter's tap. Its free row's Treasure (+0.50) casts Tracker this turn.
  `convertTokenValue` paid a full mana source only while the mana
  permanents, tapped or not, were fewer than a hand card's cost.
- **#8399:** in round 3, with its own Ulalek on the stack, Anguished
  Unmaking exiled an idle Chitterspitter (+3.84) while Swords to Plowshares
  was also in hand. Two instant answers halve `KeepAnswerThreat` to 2.0
  (#6626), and the token engine with no tokens is priced like a threat.

**Off the sample.** The scan covered every card offered 10 or more times and
never used, by the per-card counts in `games.jsonl`. Those counts undercount
casts: Swords to Plowshares (35 offers, 0 counted) was cast in seed 8585103.
- **Chimil, the Inner Sun** (13 offers in 2 games, 0 casts, every one
  priced +2.90 as a bare six-mana permanent): #8388 (new, fixed on `-1`).
  Its end-step `discover 5` declared no purpose, and `firingValue` had no
  discover term.
- **Situational, no clear miss:** Commander's Sphere's draw, Temple Bell,
  Thrill of Possibility, Ghostly Pilferer, Vile Redeemer, Fumigate (priced
  −3.3 to −10.6 against its own board), and Riot Control (a shield with
  nothing to save, #6596).

**Measured.**

| measurement | develop | fix |
|---|---|---|
| #8388 (`-1`), build against build, table A (lcc-veloci-ramp-tor, otc-most-wanted, mkc-deep-clue-sea, dsc-death-toll), seeds 8388000–015: Veloci wins | 2 / 16 | 3 / 16. 15 of 16 deals played the same game; in 8388003 Chimil was cast at its first offer (develop waited through 5 of 6) and the Veloci deck won in round 8 |
| #8388, table B (lcc-veloci-ramp-tor, blc-family-matters, m3c-tricky-terrain, otc-grand-larceny), seeds 8388100–115 | 7 / 16 | 7 / 16, all 16 deals the same game (Chimil never offered) |
| #8389 (`-2`), head to head, two seats with `ConvertTreasureCompletesCast` against two without, both seatings, seeds 8389000–015, every deck holding a Converter (lcc-ahoy-mateys, mkc-deep-clue-sea, mkc-revenant-recon, otc-most-wanted) | — | 16 / 32, 50.0% (Wilson 33.6–66.4); won both seatings on 0 deals, off 0; the same deck won both seatings in all 16 |
| `boteval strength --seeds 4` against the pin `7f9090ce8b6f` | 15 / 24 (62.5%, 42.7–78.8), Elo +89 (judged83, same commit) | `-1` and `-2`: each identical to develop, 15 / 24, Elo +89, pairs 5 (4 / 1), 7 split; the two runs match game by game |
| strength suite | 2688 / 2893 | `-1`: 2689 / 2895, with both new positions (1 passing, 1 known miss); `-2`: 2689 / 2894, with its one (passing); 0 new misses on either |

Noise in games, as expected for two rare cards. Each fix removes a clearly
wrong decision with no regression.

**Files.** Two positions join the suite's `judged` area on `-1`: the Chimil
window `judged-3b917461-1910-s1` (seed 8585300, round 13; passing, its
frozen view carrying the end-step row's declaration) and the #8399 window
(a known miss). The #8389 window is on `-2`.
