# Judged positions, judged64 (#3615, S75)

judged46's method on develop `9a10afcfa`. 24 all-heuristic four-seat
games on 3 new lineups of four precons from four different Commander
sets, chosen from the decks the measurement docs name least. Table *t*
(1–3) played 8 games at seeds 6464000 + 100·*t* + *g*, *g* = 0–7
(`--rotate --lockstep --block-grace 0 --decision-log --decision-log-mode
all`, turn budget 40, `GOMAXPROCS=1`). Decks come from the `work/s82-cards`
dump, with its 35 `reversible_card` printings flattened to their front face
and its art-series rows dropped. 0 stalls, 0 draws.

| table | decks |
|---|---|
| T1 | blc-squirreled-away, dsc-miracle-worker, mkc-deep-clue-sea, otc-desert-bloom |
| T2 | dsc-jump-scare, m3c-tricky-terrain, lcc-explorers-of-the-deep, mkc-revenant-recon |
| T3 | otc-quick-draw, blc-animated-army, m3c-eldrazi-incursion, dsc-endless-punishment |

**The sample.** judged46's weights and quota, drawn with
`random.Random(6464022 + t)`: 48 windows, 16 per table. A window qualifies
with two or more distinct non-mana moves. The weights are ×4 for a seat
that lost, ×3 for rounds 4–10 (the log's round) and ×1.5 for three or more
non-mana moves, with at most one window per game and kind. Mulligans,
forced windows and trigger orders are left out.

**The judging.** There were three blind passes, one per table. A sheet held
the board, the seat's hand, graveyards, commander damage, the last 30 log
lines, the moves without mana taps, and the oracle text of every card in
view. It did not show the bot's pick. Each disagreement was then reviewed
against the log of the rest of the turn.

- **Result:** 18 clear windows, 30 arguable. **0 misses: 0.0% of all
  windows (Wilson 0.0–7.4), and the bot agreed on 18 of 18 clear windows
  (100%, 82.4–100) after review.**
- **The review** dropped both blind disagreements it was given as clear or
  as a likely miss:
  - `T1-13`, the reveal of Cramped Vents // Access Maze for Aminatou's
    granted miracle. The prompt shows the miracle cost of both doors
    together ({4}{B}{B}{B}), and the judge read that as unpayable. The cast
    the engine then offers is one door, Cramped Vents for {B}, so the
    reveal was right.
  - `T1-03`, Bennie Bracks at the seat on 2 life. The sheet showed only the
    last attacker. Selfless Squire and Morska were already attacking, Yuma
    blocked Morska, and the attack killed the seat.
- The other 7 arguable disagreements were close calls: a Wayfarer's Bauble
  now or at the end step, an explore kept on top, a chump of Mirko at 8
  life, a face-down 2/2 poke, a Rootcast Apprenticeship mode, Ulalek at a
  player, and a 1v1 Yuma attack.

**Off the sample.** The window after `T1-13` is the miss:
`judged-d9a33676-792-s1`. With Cramped Vents offered for {B} and Kalonian
Hydra across the table, the bot passed to "wait for the main phase",
which never offers a miracle. A count over all 24 games found it is a
class: 15 granted miracle offers and none taken, against 3 of 3 printed
ones. That is filed as **#7970** and fixed on `feat/bot-r11-judged64-1`.

**Also scanned:** every card offered 12 or more times and never taken.
Curate was offered 152 times at +0.10 and Notion Rain 29 times at +0.36.
Six spells that surveil or scry and then draw declare no draw, so
`isEndStepDraw` never holds Curate for the end step before the bot's
turn. That is filed as **#7971** and fixed on `feat/bot-r11-judged64-2`.
The rest of the scan had a reason on the board: Gleeful Arsonist lost to
better casts in all 41 windows; Terminate was cast from exile, its
targets warded or worth little; Enhanced Surveillance, Chatterfang,
Drowner of Hope and Primordial Mist were priced below passing on boards
where their use was weak.

**In the suite.** judged64 adds 9 `judged` positions on
`feat/bot-r11-judged64-1`. Three are the filed misses: Cramped Vents and
Fate Unraveler for {B}, and Soaring Lightbringer for {W} beside a held
Stroke of Midnight. Develop misses all three, and the branch passes them.
The other six are blind-clear agreements: Psychosis Crawler before the
Clue, Fandaniel's punisher with no instant in the graveyard, Enhanced
Surveillance kept with an empty graveyard, three mana from Urza's Tower
spent, Cactus Preserve at the open seat, and a pass to the main phase
over a useless Abrade.

**Not done this round:** the pin's agreement on the clear windows wasn't
measured.
