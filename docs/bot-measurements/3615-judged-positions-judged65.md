# Judged positions, judged65 (#3615, S75)

judged60's method on develop `c5efa0d51` (roll-up 71). 24 all-heuristic
four-seat games on 3 new lineups of four precons from four different
Commander sets, drawn with Python's `random.Random(6565000)`. Table *t*
(1–3) played 8 games at seeds 6565000 + 100·*t* + *g*, *g* = 0–7
(`--rotate --lockstep --block-grace 0 --decision-log --decision-log-mode
all`, turn budget 40, `GOMAXPROCS=1`). Decks come from the `work/s82-cards`
dump, with its 35 `reversible_card` printings flattened to their front face
and its art-series rows dropped. 0 stalls, 0 draws.

| table | decks |
|---|---|
| T1 | blc-squirreled-away, m3c-graveyard-overdrive, lcc-veloci-ramp-tor, dsc-miracle-worker |
| T2 | mkc-blame-game, otc-quick-draw, lcc-explorers-of-the-deep, blc-animated-army |
| T3 | otc-quick-draw, m3c-eldrazi-incursion, mkc-deep-clue-sea, lcc-explorers-of-the-deep |

**The sample.** Layer B windows with two or more distinct non-mana moves,
weighted ×4 for a seat that lost, ×3 for rounds 4–10 (the view's round)
and ×1.5 for three or more non-mana moves, at most one window per game and
kind. Each table's quota was 3 target, 2 activate, 3 cast, 2 block,
2 attack, 1 pass/hold, 1 choice and 1 land, drawn with
`random.Random(6565022 + t)`: 45 windows. Mulligans and trigger orders are
left out.

**The judging.** There were three blind passes, one per table. Each sheet
held the board, the seat's hand, graveyards, commander damage, the stack,
the last 25 log lines, the moves without mana taps, and the oracle text of
every card in view. It did not hold the bot's pick. Each clear
disagreement was then reviewed against the decision log of the rest of
the turn.

- **Result:** 17 clear blind, 3 trivial, 25 arguable. The review moved
  three clear windows to arguable, which left **14 clear windows**. There
  are **2 misses: 4.4% of all windows (Wilson 1.2–14.8), and the bot
  agreed on 12 of the 14 clear windows (85.7%, 60.1–96.0).**
- **The review dropped three clear calls:**
  - W45 (seed 6565304, round 7) was a sheet-tool error. The judge wanted
    Kiora's Follower to untap a tapped Hakbal so it could attack. Hakbal
    was tapped because the bot had already declared it as an attacker;
    the sheet did not mark attackers.
  - W38 (seed 6565302, round 7) was the judge's error. Currency Converter's
    "put a card exiled with this into its owner's graveyard" was on offer
    with nothing exiled, and the bot read that right ("nothing is exiled
    with it").
  - W25 (seed 6565200, round 8), now arguable. Nelly Borca chump-blocked a
    9/9 Hakbal at 32 life. Hakbal had 5 commander damage on her controller
    and grows on every attack, so the block buys a turn against 21.

| window | kind | seed, table, round (deck) | issue |
|---|---|---|---|
| `judged-438da013-1639-s1` (W41) | cast | 6565305, T3, round 10 (otc-quick-draw) | #7983 (partly fixed on `feat/bot-r11-judged65-1`) |
| W01, game `3048e36f` seq 660 | choice | 6565103, T1, round 5 (dsc-miracle-worker) | evidence on #7331 (claimed) |

- **#7983** is new. Radical Idea's jump-start was passed with Dunes of the
  Dead and an Island in hand at 11 lands. It was priced at −1.40 against
  passing, and Radical Idea was cast 4 times in 366 offers over the 24
  games. There are two causes:
  - The row declared no `Draws`. 55 more instants and sorceries with a
    plain "Draw a card." line have the same gap.
  - The jump-start's discard was charged `fuelValue`, a whole card in hand
    on top of the land's worth. Thrill of Possibility's discard is charged
    what the card is worth.

  With both fixed the window is +1.00, and it is still passed: on an
  opponent's turn the bar is `InstantThreshold` (1.50). It stays a known
  miss.
- The W01 surveil binned a Swamp at 3 lands, with a Plains, Black Market
  Connections and two six-drops in hand. That is #7331's cause (surveil
  choices), which session c2-c has claimed.

**Also scanned:** cards offered 12 or more times and never taken.
- **#7986** is new. Grasp of Fate was offered 36 times in two games and
  never cast. It was a +0.90 enchantment, because its per-opponent exile
  declared nothing. At seed 6565100 round 6 it would have exiled Disa the
  Restless, and the bot cast Spirit-Sister's Call instead. It is fixed on
  `feat/bot-r11-judged65-2`, and the window is `judged-7643b5f0-888-s3`.
- The rest of the list was right not to cast, or was outbid every time:
  - Temple Bell (523 offers) is symmetric.
  - Otherworldly Escort (31) was outbid by a better play in every window.
  - Showstopping Surprise (50) would have hit the bot's own board.
  - Currency Converter's second row (87) had nothing exiled.
  - Kiora's Follower (31) was offered only useless untaps, or ones worth
    nothing.

**Measured #7983** (`feat/bot-r11-judged65-1`) on develop `22d06c4a2` (#7999):

| measure | result |
|---|---|
| T2 and T3 replayed, the same 16 deals, develop against the branch | the same winner in 15 of 16 games; Radical Idea was cast 3 times in 380 offers on develop and 5 times in 203 on the branch, because a cast uses the card up |
| `boteval strength --seeds 4` against the pin | develop and the branch both 16 / 24, 66.7% (46.7–82.0), Elo +120; the same 24 games, winner and turn |
| strength suite | the branch 2552 of 2776 against develop's 2552 of 2775: only `judged-438da013-1639-s1`, added as a known miss |

A first version priced every discarded card by `discardCost`, and it broke
`TestBombardmentCopyOnItsWindow`. A spell's `cardValue` can be below the
`Weights.Hand` its own cast is charged, so Radical Idea pitched the Ponder
that Arcane Bombardment wanted cast. `AltDiscardByCard` now prices a
discarded land only.

`TestPlainDrawSpellsDeclareTheirDraws7983` pins the 56 declarations, and
`TestJumpStartDiscardIsPricedAsADiscard` pins the jump-start's price in the
window, above passing with `AltDiscardByCard` and below it without.

**Left for #7983:**
- 58 cantrips with an unconditional "Draw a card." line declare no
  `Purpose` at all, such as Expedite, Gitaxian Probe, Befuddle, Wildsize and
  Tormenting Voice. A first purpose may change how they are priced, so each
  needs its own measurement.
- The window is still a miss on an opponent's turn.
