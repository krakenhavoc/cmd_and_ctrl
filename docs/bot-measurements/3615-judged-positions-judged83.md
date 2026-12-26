# Judged positions, judged83 (#3615, S75)

judged80's method on develop `f517d34bb` (roll-up 102). 24 all-heuristic
four-seat games on 3 new lineups of four precons, each from four different
Commander sets, with no deck on two tables. Table *t* (1–3) played 8 games
at seeds 8383000 + 100·*t* + *g*, *g* = 0–7 (`--rotate --lockstep
--block-grace 0 --decision-log --decision-log-mode all --oracle-text`,
turn budget 40, `GOMAXPROCS=1`). No judged73–82 round used these seeds.
Decks come from the `work/s82-cards` dump, with its 35 `reversible_card`
printings flattened to their front face, its 2,411 art-series rows dropped
and its 27 doubled `X // X` names cut. All twelve decks loaded on develop
with no local patch. There were 0 stalls and 0 draws. Games ran 8 to 22
rounds, median 13.5. Three games' decision logs reached the 256 MiB cap
late in the game (one on T1, two on T2); their later windows were
not in the pool.

| table | decks |
|---|---|
| T1 | dsc-jump-scare, lcc-explorers-of-the-deep, mkc-revenant-recon, otc-grand-larceny |
| T2 | m3c-tricky-terrain, blc-family-matters, dsc-death-toll, otc-desert-bloom |
| T3 | lcc-ahoy-mateys, mkc-blame-game, m3c-creative-energy, blc-squirreled-away |

**The sample.** judged46's weights and quota, drawn with
`random.Random(8383022 + t)`: 48 windows, 16 per table (3 target, 3
activate, 4 cast, 2 block, 2 attack, 1 pass, 1 choice). A window qualifies
with two or more distinct non-mana moves that are not all passes (7052,
5166 and 5148 candidates). The weights are ×4 for a seat that lost, ×3 for
rounds 4–10 and ×1.5 for three or more non-mana moves, with at most one
window per game and kind. Mulligans, trigger orders and the commander's
zone choice are left out.

**The judging.** There were three blind passes, one per table. Each sheet
held the board (tapped, attacking, counters, summoning sickness, goad), the
seat's hand, the command zones, graveyards and exile, commander damage, the
stack, the last 30 log lines, the moves without mana taps, and the Oracle
text of every card in view. It did not show the bot's pick. Each
disagreement was then reviewed against the decision log and the rest of
the game.

- **Result:** 25 clear windows, 22 arguable and 1 trivial. **4 misses: 8.3%
  of all windows (Wilson 3.3–19.6). The bot agreed on 21 of 25 clear
  windows (84.0%, 65.3–93.6).** The blind passes had 29 clear windows and
  8 disagreements on them.
- **The review** made four blind calls arguable:
  - `T3-14` (seed 8383304, round 5): the bot's own Sawhorn Nemesis had
    chosen heuristic1, and Overclocked Electromancer attacked heuristic0.
    heuristic0's only creature was suspected and couldn't block; Nelly
    Borca would have blocked at heuristic1. The price at the chosen seat is
    undoubled all the same (#8370, filed).
  - `T1-12` (seed 8383105, round 8): a gang block that kills the 6/6
    Merfolk is as good as the judge's chump.
  - `T1-15` (seed 8383104, round 9): Currency Converter's free tap waits
    for a later window in the same turn.
  - `T2-10` (seed 8383203, round 4): Skola Grovedancer over Sakura-Tribe
    Elder with no land in hand.

| window | kind | seed, table, round | issue |
|---|---|---|---|
| `judged-8ba342f9-1528-s3` (`T3-02`) | activate | 8383305, T3, round 8 (m3c-creative-energy) | #8366 (fixed), #8368 (known miss) |
| `judged-dd43aba7-299-s2` (`T3-01`) | cast | 8383301, T3, round 3 (mkc-blame-game) | #8367 (fixed) |
| `judged-8662df4a-1259-s0` (`T2-16`) | choice | 8383204, T2, round 7 (m3c-tricky-terrain) | #8349 (known miss) |
| `T2-05` | activate | 8383207, T2, round 6 (m3c-tricky-terrain) | #8369 (filed) |

- **#8366:** at 1 life with no creatures, the bot put Oblivion Stone's fate
  counter on an opponent's Gisela (+22.00). That spares Gisela from the
  Stone's own wipe and taps the Stone. The fate-counter clause wasn't
  Beneficial, so the pick was priced as removal. Declared, it prices at
  −0.09.
- **#8368:** in the same window, the wipe is priced at +1.93, below Eldrazi
  Displacer (+3.08), against four attackers due next round. The sweep price
  doesn't read the crack-back it survives (tier 3). The window is a known
  miss under this issue.
- **#8367:** Unexplained Absence exiled a Talisman and two 2-drops on turn
  3 (+8.46) over the commander (+6.34). Each pick hands its controller a
  cloaked 2/2, which wasn't declared. Declared per seat clause as Reality
  Shift's manifest is (#7894), the Absence prices at +2.09 and the
  commander goes first.
- **#8349** (evidence added): The Eldest Reborn's discard threw Staff of
  Compleation (kept at 1.0) and kept Copy Land and Rampant Growth (2.0
  each) with 21 lands out. No `Config` switch moves it.
- **#8369:** Wonderscape Sage returned a basic Forest and discarded. A
  tapped Urza's Tower would have drawn with no discard. All twelve returns
  tie at +0.60: #8069's return cost reads tokens only.

**Off the sample.** The scan covered every card offered 10 or more times and
never used, by the per-card counts in `games.jsonl`. Those counts undercount
activations: Thassa's unblockable grant and Ant Queen's Insects were taken
in the decision logs. No clear miss was found:
- Temple Bell (592 offers), Enhanced Surveillance (484), Thrill of
  Possibility (249) and Mind Stone's draw: situational, as in judged82.
- Aethersphere Harvester's crew and lifelink (238): crew was priced below
  passing with no attack for it, or it tapped a blocker the seat needed.
- Mimic Vat (#8194) and Polluted Cistern (#8251) are filed.

**Measured** (branch `feat/bot-r11-judged83-1`, #8366 and #8367). Both
fixes are catalog declarations, so every seat reads them. The measurement
is build against build: develop `f517d34bb` against the fix, the same
seeded deals on each (`--rotate --lockstep --block-grace 0`, turn budget
40, `GOMAXPROCS=1`).

| measurement | develop | fix |
|---|---|---|
| table A, every deck holding one of the cards (m3c-creative-energy, mkc-blame-game, mkc-deadly-disguise, mkc-deep-clue-sea), seeds 8366000–015 | — | 12 of 16 deals played the same game. Of the 4 that changed, two kept the same winner and two changed winners in each direction |
| table B, two holders against two without (m3c-creative-energy, mkc-blame-game, otc-desert-bloom, lcc-blood-rites), seeds 8366100–115: the holders' wins | 8 / 16, 50.0% (Wilson 28.0–72.0) | 9 / 16, 56.2% (33.2–76.9). 14 of 16 deals played the same game; the fix won the one deal whose winner changed (8366106) |
| `boteval strength --seeds 4` against the pin `7f9090ce8b6f` | 15 / 24, 62.5% (42.7–78.8), Elo +89, pairs 5 (4 / 1), 7 split, 0 stalls | identical, game by game |
| strength suite | 2688 / 2893 | 2689 / 2896, 0 new misses |

Noise in games, as expected for two cards; the fix removes two clearly
wrong decisions with no regression.

**Files.** Three positions join the suite's `judged` area: the #8367
window (passing), the #8366 / #8368 window (a known miss under #8368) and
the #8349 window (a known miss). Each new position carries the view the
fix's server sends: the Stone window's fate-counter clause is
`beneficial`, and the Absence window's hand card declares its four
face-down returns. `judged83_declarations_test.go` strips each declaration
and checks the game's pick comes back.
