# Judged positions, judged87 (#3615, S75)

judged80's method on develop `0d46e8755` (roll-up 105), with the sample
held to the middle game. 24 all-heuristic four-seat games on 3 new lineups
of four precons, each from four different Commander sets, with no deck on
two tables. Table *t* (1–3) played 8 games at seeds 8787000 + 100·*t* +
*g*, *g* = 0–7 (`--rotate --lockstep --block-grace 0 --decision-log
--decision-log-mode all --oracle-text`, turn budget 40, `GOMAXPROCS=1`).
No judged73–86 round used these seeds. Decks come from the `work/s82-cards`
dump, with its 35 `reversible_card` printings flattened to their front
face, its 2,411 art-series rows dropped and its 27 doubled `X // X` names
cut. All twelve decks loaded on develop with no local patch. There were 0
stalls and 0 draws. Games ran 8 to 18 rounds, median 12. Two decision
logs hit the 256 MiB cap late in the game (35 records on T1 and 505 on
T3), so those windows were not in the pool.

| table | decks |
|---|---|
| T1 | dsc-miracle-worker, blc-family-matters, mkc-revenant-recon, otc-desert-bloom |
| T2 | lcc-ahoy-mateys, m3c-creative-energy, dsc-endless-punishment, otc-grand-larceny |
| T3 | mkc-blame-game, blc-animated-army, lcc-veloci-ramp-tor, m3c-eldrazi-incursion |

**The sample.** judged46's quota and weights, with only rounds 5–10 in the
pool. It drew 48 windows with `random.Random(8787022 + t)`, 16 per table:
3 target, 3 activate, 4 cast, 2 block, 2 attack, 1 pass and 1 choice. A
window qualifies when it offers two or more distinct non-mana moves that
are not all passes; the tables had 3217, 2900 and 3367 candidates. A
window from a seat that lost weighs ×4, and one with three or more
non-mana moves ×1.5. Each game gives at most one window of each kind.
Mulligans, trigger orders and the commander's zone choice are left out.

**The judging.** Each table had one blind pass. Each sheet held the board
(tapped, attacking, counters, summoning sickness), the seat's hand, the
command zones, graveyards and exile, the stack, the last 30 log lines,
the moves, and the Oracle text of every card in view. It did not show the
bot's pick. Each disagreement was then reviewed against the decision log
and the rest of the game.

- **Result:** 24 clear windows, 23 arguable and 1 trivial. **1 miss: 2.1%
  of all windows (Wilson 0.4–10.9). The bot agreed on 23 of 24 clear
  windows (95.8%, 79.8–99.3).** The blind passes had 27 clear windows and
  4 disagreements on them.
- **The review** made three blind calls arguable:
  - `T1-08` (seed 8787101, round 5): Swords to Plowshares on a fresh
    Wingmate Roc at instant speed is a fair use of removal on the biggest
    flier at the table.
  - `T1-12` (seed 8787104, round 7): Skullclamp went onto Yuma before
    Elvish Mystic was cast. In the same turn the bot cast the Mystic,
    clamped it for two cards and moved the clamp back to Yuma. Nothing
    else in hand wanted that mana.
  - `T2-09` (seed 8787203, round 6): Pongify on the bot's own Sower of
    Temptation, in response to Swords to Plowshares aimed at it, fizzles
    the Swords. The bot gets a 3/3 Ape instead of 2 life, and both
    players spend a card.

| window | kind | seed, table, round | issue |
|---|---|---|---|
| `judged-588aff0b-1117-s0` (`T1-01`) | activate | 8787100, T1, round 7 (dsc-miracle-worker) | #8415 (fixed) |

- **#8415:** with six mana in its own main phase, the bot activated Hall
  of Heliod's Generosity to put Fear of Sleep Paralysis on top of its
  library (+11.80) instead of casting Demon of Fate's Design (+9.69). The
  row declares no purpose, so its graveyard target took the
  return-to-hand price, the card's whole board value. A card on top of
  the library is only the next draw. Behind
  `Config.PriceLibraryTopReturns` such a card is priced as a tutor to the
  top is, at `TutorWeight` hands (+2.30 here), and never above its return
  to hand. The Demon is cast.

**Off the sample.** The scan covered every card offered 10 or more times
and never used, by the per-card counts in `games.jsonl`. No clear miss was
found:
- Follow the Bodies (28 offers) sat at the flat +0.60 of a spell that
  declares nothing. Declared as `Purpose{Tokens: 1}`, as the catalog's
  other investigate spells are, it prices at +0.10, so that declaration
  would make it worse. A three-mana sorcery that makes one Clue lost to
  Forger's Foundry (+0.80). Filed as #8416 and closed as not a miss: its
  gravestorm count is not priced, but nothing in these games turned on it.
- Temple Bell, Enhanced Surveillance, Boros Reckoner and Starstorm are
  situational, as in earlier rounds.
- The Eldest Reborn's draw-step offers are Aminatou's miracle cast
  (#7970).

**Measured** (branch `feat/bot-r11-judged87-1`, #8415). The measurement is
build against build: develop `0d46e8755` against the fix, on the same
seeded deals (`--rotate --lockstep --block-grace 0`, turn budget 40,
`GOMAXPROCS=1`). dsc-miracle-worker is the only precon holding a row of
this kind.

| measurement | develop | fix |
|---|---|---|
| table A (dsc-miracle-worker, otc-quick-draw, lcc-blood-rites, m3c-tricky-terrain), seeds 8415000–015: the holder's wins | 2 / 16, 12.5% (Wilson 3.5–36.0) | 2 / 16 (3.5–36.0). 14 of 16 deals played the same game, and the 2 that changed kept their winner |
| table B (blc-squirreled-away, dsc-miracle-worker, mkc-deep-clue-sea, otc-most-wanted), seeds 8415100–115: the holder's wins | 8 / 16, 50.0% (28.0–72.0) | 8 / 16 (28.0–72.0). 12 of 16 deals played the same game, and the 4 that changed kept their winner |
| `boteval strength --seeds 4` against the pin `7f9090ce8b6f` | 15 / 24, 62.5% (42.7–78.8), Elo +89, 0 stalls | identical, game by game |
| strength suite | 2696 / 2902 (the new position missed) | 2697 / 2902, 0 new misses |

The game results are noise, as expected for one card in one deck. The fix
removes a clearly wrong decision and causes no regression.

**Files.** The `T1-01` window joins the suite's `judged` area, where it
passes. `issue8415_test.go` checks that the window takes the Hall's row
again with the switch off.
