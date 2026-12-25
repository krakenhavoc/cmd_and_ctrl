# Judged positions, judged82 (#3615, S75)

judged80's method on develop `06163a87d` (roll-up 96). 24 all-heuristic
four-seat games on 3 new lineups of four precons, each from four different
Commander sets, with no deck on two tables. Table *t* (1–3) played 8 games
at seeds 8282000 + 100·*t* + *g*, *g* = 0–7 (`--rotate --lockstep
--block-grace 0 --decision-log --decision-log-mode all --oracle-text`,
turn budget 40, `GOMAXPROCS=1`). No judged73–81 round used these seeds.
Decks come from the `work/s82-cards` dump, with its 35 `reversible_card`
printings flattened to their front face, its 2,411 art-series rows dropped
and its 27 doubled `X // X` names cut. All twelve decks loaded on develop
with no local patch. There were 0 stalls and 0 draws. Games ran 10 to 20
rounds, median 12.5.

| table | decks |
|---|---|
| T1 | dsc-endless-punishment, mkc-deadly-disguise, otc-quick-draw, lcc-veloci-ramp-tor |
| T2 | m3c-graveyard-overdrive, blc-peace-offering, dsc-miracle-worker, otc-most-wanted |
| T3 | lcc-blood-rites, mkc-deep-clue-sea, blc-animated-army, m3c-eldrazi-incursion |

**The sample.** judged46's weights and quota, drawn with
`random.Random(8282022 + t)`: 48 windows, 16 per table (3 target, 3
activate, 4 cast, 2 block, 2 attack, 1 pass, 1 choice). A window qualifies
with two or more distinct non-mana moves that are not all passes (4775,
5118 and 5039 candidates). The weights are ×4 for a seat that lost, ×3 for
rounds 4–10 and ×1.5 for three or more non-mana moves, with at most one
window per game and kind. Mulligans and trigger orders are left out.

**The judging.** There were three blind passes, one per table. Each sheet
held the board (tapped, attacking, counters, summoning sickness), the
seat's hand, the graveyards and exile, commander damage, the stack and any
pending choice, the last 30 log lines, the moves without mana taps, and
the Oracle text of every card in view. It did not show the bot's pick.
Each disagreement was then reviewed against the rest of the game's log.

- **Result:** 21 clear windows, 23 arguable and 4 trivial. **1 miss: 2.1%
  of all windows (Wilson 0.4–10.9). The bot agreed on 20 of 21 clear
  windows (95.2%, 77.3–99.2).** The blind passes had 23 clear windows and
  3 disagreements on them.
- **The review** changed two blind calls:
  - `T1-13` (seed 8282106, round 8) is arguable. The bot made Mimic Vat's
    hasty Deathmist Raptor copy with its own Cultivate on the stack; the
    judge would let the Cultivate resolve first. The mana and the attack
    are the same either way.
  - `T2-12` (seed 8282206, round 10) is arguable. The bot levelled
    Alchemist's Talent (its Treasures make two mana from then on) with the
    two mana Terminate needs, then attacked for the kill. The judge would
    keep Terminate up. Every opponent was tapped out.
  - `T2-08`'s blind call matched the bot. It only looked like a
    disagreement because the label holds an em dash.

| window | kind | seed, table, round | issue |
|---|---|---|---|
| `judged-a6d0087b-1341-s2` (`T1-07`) | choice | 8282100, T1, round 7 (otc-quick-draw) | #8349 (new, known miss) |

- **#8349:** Frantic Search, copied by Stella Lee, discards two from
  Pollywog Prodigy, a Mountain and Skullclamp, with Triton Shorestalker (a
  1/1) on the seat's battlefield and eight lands. The bot threw the Mountain
  and Skullclamp (3.25) and kept the 1/3. `handKeepValue` prices the clamp
  at its permanent value (2.30) with none of its draws. Adding one killing
  equip's net draws (0.45) still doesn't reach the 1/3, so a fix has to
  price the clamp as an engine (tier 3). The window joins the suite as a
  known miss.

**Off the sample.** The scan covered every card offered 10 or more times
and never used.
- **#8348** (new, waits on an owner decision): in seed 8282101 the
  `lcc-veloci-ramp-tor` seat had two lands on round 2 and Thunderherd
  Migration in hand. It passed both main phases: `hold up: 1 mana for Swords
  to Plowshares (+1.12) over cast spell (declared purpose) (+0.80)`. The hold
  was for Swords at Kaust, a 2/2 commander (+2.23, kept at half). Migration
  was offered 25 times in two games and never cast. A switch that kept the
  ramp line on ramp-first's rounds when every held card is held removal
  passed the window, changed no game (head to head 32 / 64, every deal
  split; `boteval strength` identical to develop, 16 / 24, Elo +120). But it
  fails three heuristic tests that keep such a hold:
  #8009's two Fellwar Stone tests (the hold stands when the rock can't keep
  the Swords payable) and `TestResculptsFourFourIsNoReasonToHoldOverTheTurnTwoRock`
  (an undeclared Resculpt at a 2/1 is held over a turn-2 Signet). The owner's
  ramp-first rule also treats removal at a commander as a real threat. So it
  isn't shipped. The window is `judged-59b95793-279-s0`, a known miss.
- **Situational:**
  - Boros Reckoner's first strike (206 offers), Kaza, Roil Chaser's
    discount (168), Demon of Fate's Design (136), Temple Bell (123) and Dusk
    Legion Sergeant (113).
  - Eldritch Immunity (134) and Thrill of Possibility (131, always behind a
    better cast or a held Infernal Grasp).
  - The Eldrazi seat's Swords to Plowshares (72 offers in one game it won):
    every target was its own creature or worth less than its plays.
  - Ghirapur Orrery, Spine of Ish Sah, Walking Ballista and Mortivore:
    mana-hungry rows behind better casts.

**Measured.** This branch changes no policy. It adds the round file and
two known-miss positions, so `boteval strength --seeds 4` against the pin is
develop's: 16 / 24, 66.7% (Wilson 46.7–82.0), Elo +120, pairs 5 / 1 and 6
split. The suite is 2675 / 2878 on develop and 2675 / 2880 here, with 0 new
misses.

**Files.** Two positions join the suite's `judged` area as known misses:
the #8348 window and the #8349 window.
