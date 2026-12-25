# Judged positions, judged67 (#3615, S75)

judged46's method, on develop `a21c0e575` (#7981). 24 all-heuristic
four-seat games on 3 new lineups. Each lineup is four precons from four
different Commander sets, chosen from the decks the measurement docs name
least. Table *t* (1–3) played 8 games at seeds 6767000 + 100·*t* + *g*,
*g* = 0–7 (`--rotate --lockstep --block-grace 0 --decision-log
--decision-log-mode all`, turn budget 40, `GOMAXPROCS=1`). Decks come
from the `work/s82-cards` dump, with its 35 `reversible_card` printings
flattened to their front face and its art-series rows dropped. There
were 0 stalls and 0 draws. Four games' decision logs (three on T2, one on T3) hit the 256 MiB cap
in their last rounds, so those rounds could not be sampled.

| table | decks |
|---|---|
| T1 | otc-grand-larceny, lcc-veloci-ramp-tor, dsc-endless-punishment, m3c-tricky-terrain |
| T2 | blc-squirreled-away, otc-desert-bloom, mkc-revenant-recon, m3c-eldrazi-incursion |
| T3 | dsc-miracle-worker, lcc-explorers-of-the-deep, mkc-blame-game, otc-quick-draw |

**The sample.** judged46's weights and quota, drawn with
`random.Random(6767022 + t)`, 16 windows per table, 48 in all. A window
qualifies when it has two or more distinct non-mana moves. The weights
are ×4 for a seat that lost, ×3 for rounds 4–10 (the log's round) and
×1.5 for three or more non-mana moves. At most one window per game and
kind is drawn. Mulligans and trigger orders are left out.

**The judging.** There were three blind passes, one per table. Each sheet
held the board, the seat's hand, graveyards, commander damage, the stack,
the last 30 log lines, the moves without mana taps, and the oracle text
of every card in view. It did not show the bot's pick. Each disagreement
was then reviewed against the log of the rest of the turn.

- **Result:** 31 clear windows and 17 arguable. There are **3 misses:
  6.3% of all windows (Wilson 2.1–16.8). The bot agreed on 28 of 31 clear
  windows (90.3%, 75.1–96.7).**
- **The review** kept all 3 blind clear disagreements. The arguable windows
  where the bot differed from the judge (12) are not counted as misses.

| window | kind | seed, table, round (deck) | issue |
|---|---|---|---|
| `judged-ffddfdd9-1496-s2` | attack | 6767101, T1, round 7 (lcc-veloci-ramp-tor) | #8017 (fixed on `feat/bot-r11-judged67-1`) |
| `judged-5c1203fb-1786-s2` | activate | 6767207, T2, round 9 (m3c-eldrazi-incursion) | evidence on #8010 (claimed; `feat/bot-r11-judged66-2`) |
| `judged-9b88819f-1789-s2` | cast | 6767203, T2, round 10 (m3c-eldrazi-incursion) | evidence on #7150 (claimed) |

- **#8017 is new.** A two-turn race at a seat on 14 declared four
  attackers. Marauding Raptor was left beside Ugin, the Ineffable on 1
  loyalty, whose controller had no creature and no untapped land. The bot
  passed on 37 life. `raceAttack` keeps every creature outside the swing
  home, and `sureWalkerKill` (#7611) is asked only after the race. The
  round had three more undefended-walker windows. None of them is clear,
  because the swing needed every attacker: an all-in kill at a seat on 3,
  a race of 13 + 18 at 27, and one of 7 + 17 at 24.
- **Endbringer's end-step ping**, free because Endbringer untaps in the
  next player's untap step, was passed at −0.00. This fits #8010.
- **Frantic Search** was priced +0.10 in all 40 of its offers. In the
  judged window it untaps the lands that cast Cayth, Famed Mechanist this
  main phase. This fits #7150's free-value class.

**Also scanned:** every card offered 12 or more times and never taken.
None is a clear miss:

- Crackling Spellslinger was offered 197 times and never cast. It is held
  as a flash creature "for an opponent's turn", but a main-phase cast
  always spends the mana first. That is arguable.
- Ainok Strike Leader's sacrifice (470 offers), Magus of the Candelabra
  and Kiora's Follower (untaps with nothing tapped) were never used, and
  correctly so.
- Midnight Crusader Shuttle and Smoldering Stagecoach weren't crewed
  (nothing to attack, or they tap needed blockers).
- Mimic Vat (+0.50) and Theater of Horrors' ping (+0.25) lost to better
  plays.

**In the suite.** judged67 adds 5 `judged` positions on
`feat/bot-r11-judged67-1`: the #8017 miss and four agreements. The
agreements are a −1/−1 counter that kills Forest Dryad rather than
shrinking Omo, Ancient Stone Idol blocking Shrine of the Forsaken Gods,
haste for a summoning-sick Flaming Tyrannosaurus, and no block with a
face-down Exalted Angel that can't be turned up. The two claimed windows
are not added, so the lanes that own them can add them with their fixes.

**Not done this round:** the pin's agreement on the clear windows wasn't
measured.
