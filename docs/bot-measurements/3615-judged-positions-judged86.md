# Judged positions, judged86 (#3615, S75)

judged85's method on develop `0d46e8755` (roll-up 105). 24 all-heuristic
four-seat games on 3 new lineups of four precons, each from four different
Commander sets, with no deck on two tables. The twelve decks are the twelve
judged85 did not seat, and no table repeats a pair judged84 seated together.
Table *t* (1–3) played 8 games at seeds 8696000 + 100·*t* + *g*, *g* = 0–7
(`--rotate --lockstep --block-grace 0 --decision-log --decision-log-mode all
--oracle-text`, turn budget 40, `GOMAXPROCS=1`). No earlier round used these
seeds: judged84's were 8484xxx, judged85's 8585xxx, and the 8686xxx range is
taken. Decks come from the `work/s82-cards` dump, with its 35
`reversible_card` printings flattened to their front face, its 2,411
art-series rows dropped and its 27 doubled `X // X` names cut to one. All
twelve decks loaded on develop with no local patch. There were 0 stalls and
0 draws. Games ran 9 to 17 rounds, median 12.5, and no decision log reached
its cap.

| table | decks |
|---|---|
| T1 | blc-family-matters, dsc-jump-scare, lcc-explorers-of-the-deep, mkc-blame-game |
| T2 | blc-squirreled-away, dsc-death-toll, m3c-tricky-terrain, otc-desert-bloom |
| T3 | lcc-ahoy-mateys, m3c-creative-energy, mkc-revenant-recon, otc-grand-larceny |

**The sample.** judged46's weights and quota, drawn with
`random.Random(8696022 + t)`: 48 windows, 16 per table (3 target, 3
activate, 4 cast, 2 block, 2 attack, 1 pass, 1 choice). A window qualifies
with two or more distinct non-mana moves that are not all passes and a pick
that is not forced (4742, 5885 and 6308 candidates). The weights are ×4 for
a seat that lost, ×3 for rounds 4–10 (the record's `turn` is the round) and
×1.5 for three or more non-mana moves, with at most one window per game and
kind. Mulligans, land plays, trigger orders and the commander's zone choice
are left out.

**The judging.** There were three blind passes, one per table. Each sheet
held the board (tapped, counters, summoning sickness, face-down), the
seat's hand, the command zones, graveyards and exile, commander damage, the
stack, any pending choice, the last 30 log lines, the moves without mana
taps, and the Oracle text of every card in view. It did not show the bot's
pick. Each disagreement was then reviewed against the decision log and the
rest of the turn.

- **Result:** 14 clear windows, 29 arguable and 5 trivial. **1 miss: 2.1%
  of all windows (Wilson 0.4–10.9). The bot agreed on 13 of 14 clear
  windows (92.9%, 68.5–98.7).** The blind passes had 15 clear windows and
  2 disagreements on them.
- **The review** changed three blind calls:
  - `T1-05` (seed 8696101, round 10), clear to trivial: Panoptic
    Projektor's tap with no face-down spell to cast is idle, but it costs
    nothing. The Commander's Sphere the judge wanted was cast next.
  - `T3-11` (seed 8696300, round 12), clear to arguable: the blocks are
    declared one at a time. The whole assignment put Erdwal Illuminator on
    Keiga and chumped all five attackers, which is the judge's plan with a
    different chump on Thieving Varmint.
  - `T2-07` (seed 8696205, round 5), arguable to clear: the judge
    preferred Garruk's Uprising. The review found that the bot's Finale of
    Promise for X=8 picked no target (the graveyard held only an
    enchantment) and did nothing for all ten mana.

| window | kind | seed, table, round | issue |
|---|---|---|---|
| `judged-53b0dded-828-s0` (`T2-07`) | cast | 8696205, T2, round 5 (otc-desert-bloom) | #8414 (fixed on `-1`) |

- **#8414:** the bare `Cast Finale of Promise for X=N`, offered beside the
  targeted casts, took the flat cast price, +0.6 a point of X, in every
  game it was offered. Both clauses are "up to one", and their picks are
  the whole effect, so the bare cast does nothing. With no instant or
  sorcery in the graveyard, it is the only Finale move.

**Arguable, noted.** Memory from the graveyard at round 5 over an Olivia's
Wrath that kills two small creatures (`T3-09`). Unexplained Absence cast in
the main phase on Wingmate Roc beside a lethal swing (`T1-03`). Zegana's
adapt in an all-in turn (`T1-06`). Castle Vantress's scry over a Room
(`T1-04`). Skullclamp onto a host it doesn't kill (`T2-01`; #7619's rule
prices the X/1 it leaves).

**Off the sample.** The `games.jsonl` "offered and never taken" counts
undercount use: Merfolk Sovereign (189 offers, 0 counted) was activated in
seed 8696102, round 6. Each card offered 10 or more times with none
counted was read against the decision log: Rampant Growth (0.1 late, once
the lands were out), Mirrormade, Vorel of the Hull Clade, Tishana, The
Indomitable and Mimic Vat (each lost to a better cast that turn), Thrill of
Possibility (each discard priced below the pass), and Temple Bell and
Mind Stone's draw (held mana). None is a clear miss.

**Files.** The `T2-07` window joins the suite's `judged` area on `-1` as
`judged-53b0dded-828-s0`. Its frozen view carries the card's new
declaration. It passes with `RefuseUntargetedEmptyCast` and is missed with
it off (`suite/issue8414_test.go`).
