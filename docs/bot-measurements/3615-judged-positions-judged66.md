# Judged positions, judged66 (#3615, S75)

judged64's method on develop `0af10d778`. 24 all-heuristic four-seat games
on 3 new lineups of four precons, each from four different Commander sets.
Table *t* (1–3) played 8 games at seeds 6666000 + 100·*t* + *g*, *g* = 0–7
(`--rotate --lockstep --block-grace 0 --decision-log --decision-log-mode
all`, turn budget 40, `GOMAXPROCS=1`). Decks come from the `work/s82-cards`
dump, with its 35 `reversible_card` printings flattened to their front face
and its art-series rows dropped. 0 stalls, 0 draws.

| table | decks |
|---|---|
| T1 | otc-grand-larceny, blc-family-matters, lcc-veloci-ramp-tor, dsc-death-toll |
| T2 | mkc-deadly-disguise, blc-peace-offering, m3c-graveyard-overdrive, lcc-blood-rites |
| T3 | otc-most-wanted, mkc-blame-game, dsc-endless-punishment, m3c-creative-energy |

**The sample.** judged46's weights and quota, drawn with
`random.Random(6666022 + t)`: 48 windows, 16 per table (3 target, 3
activate, 4 cast, 2 block, 2 attack, 1 pass, 1 choice). A window qualifies
with two or more distinct non-mana moves. The weights are ×4 for a seat
that lost, ×3 for rounds 4–10 and ×1.5 for three or more non-mana moves,
with at most one window per game and kind. Mulligans and trigger orders are
left out.

**The judging.** There were three blind passes, one per table. A sheet held
the board, the seat's hand, graveyards, commander damage, the stack, the
last 30 log lines, the moves without mana taps, any pending choice and the
oracle text of every card in view. It did not show the bot's pick. Each
disagreement was then reviewed against the rest of the turn's log.

- **Result:** 18 clear windows and 30 arguable. **2 misses: 4.2% of all
  windows (Wilson 1.2–14.0). The bot agreed on 16 of 18 clear windows
  (88.9%, 67.2–96.9).**
- **The review** changed six blind clear calls:
  - Two were judge errors. The first round of sheets didn't print the
    `attacking_target` and `blocking_target` fields:
    - `T1-14`: Gonti was already declared in an all-in attack for the kill.
    - `T3-12`: an Aetherstorm Roc already blocked the Zulaport Cutthroat
      the judge wanted Eldrazi Displacer to eat.
  - Four became arguable:
    - `T1-05`: an Atzocan Seer regrowth in the bot's own upkeep is the
      same as one in its main phase.
    - `T1-06`: the clamp's draws on Elvish Mystic came two moves later,
      for one more {1}.
    - `T3-01`: Satya's copy of Razorfield Ripper over Sawhorn Nemesis
      was priced within 0.01, and the sheet doesn't say whom the
      Nemeses named.
    - `T3-16`: the seat holds no black source, so discarding the two
      black cards over the Mountain is defensible.

| window | kind | seed, table, round | issue |
|---|---|---|---|
| `judged-71f94594-2612-s3` (`T1-04`) | activate | 6666103, T1, round 14 (otc-grand-larceny) | #8007 (fixed on `feat/bot-r11-judged66-1`) |
| `judged-429ad12d-1824-s3` (`T2-06`) | activate | 6666206, T2, round 13 | #8008 (known miss) |

- **#8007:** the bot controls two Skullclamps, one on Ukkima, Stalking
  Shadow (3/1), and holds a hand of lands at 8 life. The second clamp
  onto Ukkima draws four cards and drains 4, but was priced as two
  cards at −0.40.
- **#8008:** Nissa, Who Shakes the World's +1 untapped Command Tower over
  Canopy Vista. Under Nissa the Vista taps for {G}{G}, which would have
  cast the Llanowar Loamspeaker in hand.

**Off the sample.** The scan was every card offered 10 or more times and
never used. Endbringer, in seed 6666302 (T3), was offered 145 pings, 97
"can't attack or block" and 24 draws, and none was used. It untaps in
every other player's untap step, but each tap was charged about −20 as
a lost blocker, at 11 life 1v1 against two Pyrogoyfs. That is filed as
**#8010** and fixed on `feat/bot-r11-judged66-2`. The rest of the scan
had a reason on the board, or is already filed: Anguished Unmaking held
is #7717, and Immortal Obligation heads-up is #7939.

**In the suite.** judged66 adds 2 `judged` positions on
`feat/bot-r11-judged66-1`:

- `judged-71f94594-2612-s3`: develop and the pin miss it, and the branch
  passes.
- `judged-429ad12d-1824-s3`: a known miss for #8008.

**Not done this round:** the pin's agreement on the clear windows wasn't
measured, and there was no third fix from the sample.
