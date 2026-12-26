# Judged positions, judged84 (#3615, S75)

judged80's method on develop `f517d34bb` (roll-up 102). 24 all-heuristic
four-seat games on 3 new lineups of four precons, each from four different
Commander sets, with no deck on two tables. Table *t* (1–3) played 8 games
at seeds 8484000 + 100·*t* + *g*, *g* = 0–7 (`--rotate --lockstep
--block-grace 0 --decision-log --decision-log-mode all --oracle-text`,
turn budget 40, `GOMAXPROCS=1`). No judged73–83 round used these seeds.
Decks come from the `work/s82-cards` dump, with its 35 `reversible_card`
printings flattened to their front face, its 2,411 art-series rows dropped
and its 27 doubled `X // X` names cut. All twelve decks loaded on develop
with no local patch. There were 0 stalls and 0 draws. Games ran 9 to 20
rounds, median 11.5.

| table | decks |
|---|---|
| T1 | blc-peace-offering, dsc-death-toll, lcc-blood-rites, otc-quick-draw |
| T2 | m3c-graveyard-overdrive, mkc-deadly-disguise, blc-squirreled-away, dsc-jump-scare |
| T3 | lcc-explorers-of-the-deep, otc-most-wanted, m3c-tricky-terrain, mkc-deep-clue-sea |

**The sample.** judged46's weights and quota, drawn with
`random.Random(8484022 + t)`: 48 windows, 16 per table (3 target, 3
activate, 4 cast, 2 block, 2 attack, 1 pass, 1 choice). A window qualifies
with two or more distinct non-mana moves that are not all passes (4768,
4600 and 5688 candidates). The weights are ×4 for a seat that lost, ×3 for
rounds 4–10 and ×1.5 for three or more non-mana moves, with at most one
window per game and kind. Mulligans and trigger orders are left out.

**The judging.** There were three blind passes, one per table. Each sheet
held the board (tapped, counters, summoning sickness), the seat's hand, the
graveyards and exile, commander damage, the stack and any pending choice,
the last 30 log lines, the moves without mana taps, and the Oracle text of
every card in view. It did not show the bot's pick. Each disagreement was
then reviewed against the decision log and the rest of the game.

- **Result:** 26 clear windows, 20 arguable and 2 trivial. **2 misses:
  4.2% of all windows (Wilson 1.2–14.0). The bot agreed on 24 of 26 clear
  windows (92.3%, 75.9–97.9).** The blind passes had 30 clear windows and
  6 disagreements on them.
- **The review** changed four blind calls:
  - `T1-13` (seed 8484103, round 8) → arguable. The judge wanted Winter,
    Cynical Opportunist to attack the seat at 8 life with no creatures, for
    2 and its mill. Winter is a 2/5 deathtouch with no vigilance, and the
    seat beside it had Rolling Hamsphere, Evercoat Ursine and Jacked Rabbit
    untapping. Keeping it home is a real line at 28 life.
  - `T3-06` (seed 8484304, round 6) → arguable. The judge looted with
    Currency Converter in the upkeep so Detective of the Month's second draw
    makes the tenth permanent and the city's blessing. The bot's Converter
    Rogue token is that tenth permanent too.
  - `T3-07` (seed 8484301, round 12) → arguable. The judge wanted Dire Fleet
    Daredevil to cast the opponent's Pongify at a 23/23 Rampant Frogantua.
    The seat had one Treasure, which Goldspan Dragon made tap for two, so
    the Daredevil took all the mana. #7322's hold is right.
  - `T3-08` (seed 8484307, round 13) → arguable. Goldspan Dragon (haste, 4
    at a seat on 9) or Angelic Sell-Sword (+6.81 vs +6.99). The seat was
    facing Steelbane Hydra, Hakbal and Alandra across the table, and the
    Sell-Sword's Mercenaries chumped the next turn.

| window | kind | seed, table, round | issue |
|---|---|---|---|
| `judged-fc548a60-744-s2` (`T3-09`) | cast (land) | 8484304, T3, round 5 (m3c-tricky-terrain) | #8394 (new, fixed on `feat/bot-r11-judged84-1`) |
| `judged-6ba9bc1a-1119-s3` (`T2-09`) | cast | 8484207, T2, round 7 (m3c-graveyard-overdrive) | #8395 (new, fixed on `feat/bot-r11-judged84-2`) |

- **#8394:** Omo, Queen of Vesuva's everything counters had made Command
  Tower and an Island an Urza's Tower and a Power-Plant. The bot played a
  Forest (+8.02) over Urza's Mine (+8.00). The Mine taps for {C}{C} there,
  and seven mana casts Benthic Anomaly this turn. The server stamped
  `produces_now` (#7249) on the battlefield and on a search's option, but
  not on a land in hand, so the land drop read the Mine as one mana. The
  bot cast the Anomaly a round later.
- **#8395:** two lands, Skullclamp, two 1/1 Insects and Pitiless
  Plunderer. The bot cast Aftermath Analyst (+1.82) over the clamp onto an
  Insect (+0.95), and the clamp went unused that turn. Clamping first draws
  two, and the Plunderer's Treasure plus the land left pays for the
  Analyst. Nothing declared that the death makes a Treasure, and each move
  was priced alone.

Both positions are frozen from the replay of their game on the combined
fix build, whose view carries the new fields (the hand Mine's
`produces_now`, the Plunderer row's `death_treasures`). The develop view
has neither, so a position frozen from the develop log could not show the
fix. Each replay played the same game as the original up to the window.

**Arguable disagreements (not misses).**
- `T2-05`: Clue's equip onto Root Elemental, over Rampant Growth or a Clue
  draw.
- `T3-03`: Aggressive Biomancy's 1/1 copies fought nothing ("every pick
  costs more than it gives"). The judge would have piled the fights on
  Hellkite Tyrant.

**Off the sample.** The scan covered every card offered 10 or more times
and never used. None was a clear miss:
- Deadly Dispute (124 offers in blc-squirreled-away): its sacrifice was
  usually Arcane Signet (−0.30). Its Food and Saproling picks (+0.10,
  +0.25) came in its own upkeep, behind "nothing worth doing", and lost in
  the main phase to the land, the commander and the creatures.
- Rampant Growth and Thunderherd Migration (+0.10 late, at 9 and 10
  lands).
- Commander's Sphere's and Mind Stone's draws.
- Drowner of Hope's tap, Mortivore's regeneration, Boros Reckoner's first
  strike, Exterminator Magmarch and Filigree Racer: situational.
- Immortal Obligation: held while the stack resolves.

**Measured.**

| | `feat/bot-r11-judged84-1` (#8394) | `feat/bot-r11-judged84-2` (#8395) |
|---|---|---|
| switch | `LandDropReadsComputedMana` | `ClampKillBeforeCast` |
| tables | T3, and blc-family-matters, dsc-death-toll, otc-desert-bloom, m3c-tricky-terrain | T2, and m3c-graveyard-overdrive, blc-squirreled-away, dsc-death-toll, otc-quick-draw |
| seeds | 8394000–015, 8394100–115 | 8395000–015, 8395100–115 |
| on vs off, both seatings | 32 / 64, 50.0% (Wilson 38.1–61.9) | 30 / 64, 46.9% (35.2–58.9) |
| deals won both seatings | on 0, off 0 (every deal split) | on 0, off 2 |
| deals that played the same game | 31 of 32 | 30 of 32 |

In deal 8395004's second seating the rule fired once (seat 3, round 7):
Skullclamp onto a Saproling drew two, then They Came from the Pipes was
cast in the same main phase, as planned. The game then went another way.
Both are noise in games. Each removes a clearly wrong decision.

`boteval strength --seeds 4` against the pin `7f9090ce8b6f` gives 15 / 24
(62.5%, Wilson 42.7–78.8), Elo +89, pairs 5 (4 / 1) and 7 split, 0 stalls.
That's identical to develop `f517d34bb` game by game, on both branches.
The suite is 2688 / 2893 on develop and 2689 / 2894 on each branch: its
one new position passes, and there are 0 new misses.

**Files.** Two positions join the suite's `judged` area, each on its fix's
branch and passing there: `judged-fc548a60-744-s2` (#8394) and
`judged-6ba9bc1a-1119-s3` (#8395). No known miss is added.
