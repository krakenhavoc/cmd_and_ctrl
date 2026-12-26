# Judged positions, judged89 (#3615, S75)

judged80's method, with the sample held to the **late game**, on develop
`c34b051fa` (roll-up 107). 24 all-heuristic four-seat games on 3 new
lineups of four precons, each from four Commander sets, with no deck on
two tables. Table *t* (1–3) played 8 games at seeds 8909000 + 100·*t* +
*g*, *g* = 0–7 (`--rotate --lockstep --block-grace 0 --decision-log
--decision-log-mode all --oracle-text`, turn budget 40, `GOMAXPROCS=1`).
No judged round used them. judged84–88 took 8484xxx–8888xxx, and data89
took 8989xxx. Decks come from the `work/s82-cards` dump, with its
`reversible_card` printings flattened to their front face, its art-series
rows dropped and its doubled `X // X` names cut. All twelve decks loaded
with no patch. The decision log's 256 MiB cap was raised to 1.5 GiB in
the local build only, so the late rounds were kept: no record was
dropped. There were 0 stalls and 0 draws. Games ran 9 to 24 rounds,
median 14.

| table | decks |
|---|---|
| T1 | blc-squirreled-away, lcc-ahoy-mateys, mkc-deadly-disguise, otc-desert-bloom |
| T2 | dsc-death-toll, m3c-eldrazi-incursion, otc-grand-larceny, lcc-explorers-of-the-deep |
| T3 | blc-family-matters, dsc-miracle-worker, m3c-graveyard-overdrive, mkc-deep-clue-sea |

**The sample.** judged46's weights and quota, drawn with
`random.Random(8909022 + t)`: 48 windows, 16 per table (3 target, 3
activate, 4 cast, 2 block, 2 attack, 1 pass, 1 choice). **Only rounds 10
and later are in the pool.** A game that ended before round 10 adds its
last two rounds (2 of the 24 games). A window qualifies with two or more
distinct non-mana moves that are not all passes (2927, 2919 and 2825
candidates). The weights are ×4 for a seat that lost and ×1.5 for three or
more non-mana moves, with at most one window per game and kind.
Mulligans and trigger orders are left out.

**The judging.** There were three blind passes, one per table. Each sheet
held the board (tapped, counters, summoning sickness, attackers and
blockers), every seat's life, commander damage, the seat's hand, the
graveyards and exile, the stack, the last 30 log lines, the moves without
mana taps, and the Oracle text of every card in view. It did not show
the bot's pick. Each disagreement was then reviewed against the decision
log and the rest of the game.

- **Result:** 20 clear windows, 27 arguable and 1 trivial. **2 misses:
  4.2% of all windows (Wilson 1.2–14.0). The bot agreed on 18 of 20 clear
  windows (90.0%, 69.9–97.2).** The blind passes had 23 clear windows and
  5 disagreements on them.
- **The review** made three blind calls arguable:
  - `T3-01` (seed 8909300, round 24): the sheet named the pick only as
    "up to one target creature", and the judge read it as Dusty Parlor's
    counters. It was Fear of Sleep Paralysis's stun, under the bot's own
    lock. Stunning the opponent's untapped Rapid Augmenter (eight
    counters) is right.
  - `T3-07` (seed 8909303, round 11): the judge wanted Thought Monitor
    first at 1 life. The bot cast Stalking Leonin and then Thought Monitor
    in the same main phase, as planned.
  - `T3-11` (seed 8909301, round 10): the judge wanted no blocks. The
    Master of Keys (then a 3/3) joined a Shapeshifter's chump on Disa the
    Restless, and the gang block killed the opposing commander.

| window | kind | seed, table, round | issue |
|---|---|---|---|
| `T3-10` | cast | 8909301, T3, round 14 (dsc-miracle-worker) | #8441 (new, fixed on `feat/bot-r11-judged89-1`) |
| `T2-05` | activate | 8909207, T2, round 14 (lcc-explorers-of-the-deep) | #8442 (new, fixed on `feat/bot-r11-judged89-2`) |

- **#8441:** on 8 life, heads-up against a seat on 6 with no flier or
  reach, the bot had The Master of Keys, a 12/12 flier, untapped. It cast
  Toxic Deluge for 6 (+9.26), paying 6, and its own Life Insurance took 1
  life for each of the seven nontoken creatures that died. It died on its
  own turn. `sweepDrainCost` (#6712) reads only the opponents' drains,
  and Life Insurance's row declared nothing. On the fix build's replay of
  the game, the Deluge is declined ("its own death triggers would take
  the bot's last life"), the Master of Keys swings for the kill, and the
  seat wins the game it lost.
- **#8442:** heads-up against a seat on 5, the bot activated Vorel of the
  Hull Clade at the opponent's Demolisher Spawn (+14.60), a 7/7 whose
  only counters were two finality counters. Its own Hakbal's +1/+1
  counter was priced +0.42. #8113 priced a counter-doubling trigger pick
  by what the doubling adds, but an activated row's target was priced as
  removal.

**Late-game reads, no miss:**
- **Lethal checks.** In `T1-14`, Merfolk Sovereign joined a flying swing
  so the kill survived Trading Post's 4 life. In `T3-14`, the bot paid
  {2} for one more Tarmogoyf in a two-turn race. In `T2-11`, Emperor
  Mihail joined a block to kill a trampling 6/6. The judges accepted all
  three.
- **Holding back blockers.** In `T1-13`, `T2-13` and `T2-14`, the bot kept
  its blockers home against a lethal crack-back, at 19, 7 and 30 life.
  Those were clear or arguable, and the judges agreed each time.
- **Wipes.** `T3-10` is #8441. No other sampled window held a wipe the
  judge wanted cast or held.
- **Alternate wins.** None came up in the 48 sampled windows. I didn't
  scan the games for one beyond the sample.

**Measured** (`feat/bot-r11-judged89-1`, #8441, on develop `30d35db0e`,
roll-up 108). Head to head, two seats with `PriceSweepOwnDeathLoss` on
against two with it off, both seatings, on T3 (seeds 8441000–015) and
`dsc-miracle-worker, blc-animated-army, lcc-blood-rites, otc-quick-draw`
(8441100–115): on 32 / 64, 50.0% (Wilson 38.1–61.9). Every deal split,
every pair ran the same length, and there were 0 stalls: noise in games,
as expected for one card. `boteval strength --seeds 4` against the pin
`7f9090ce8b6f` gives 15 / 24 (62.5%, 42.7–78.8), Elo +89, pairs 5 (4 /
1) and 7 split. That's identical to develop game by game. The suite goes
from 2700 / 2906 to 2701 / 2907, with 0 new misses. The fix removes a
clearly wrong decision: on the replay of seed 8909301 the seat wins the
game it lost. `feat/bot-r11-judged89-2`'s numbers (#8442, #8447) are on
#6980 and on those issues.

**Files.** One position joins the suite's `judged` area on
`feat/bot-r11-judged89-1` and passes there: `judged-aceed8cf-2444-s2`
(#8441), frozen from the fix build's replay, whose view carries Life
Insurance's new row. Two more join it on `feat/bot-r11-judged89-2`,
frozen from the develop log, whose views already carry what those fixes
read:
- `judged-6a003010-3019-s2` (#8447): the Will of the Sultai cast. It
  passes.
- `judged-6a003010-3020-s2` (#8442, `T2-05`): a known miss. The fix
  leaves the opponent's 7/7, but Vorel now doubles its own counters
  before the Will resolves, where the judge wanted the bot to wait for
  the Will and Thassa.
