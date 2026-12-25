# Judged positions, judged72 (#3615, S75)

judged66's method on develop `99ec60b66` (roll-up 80). 24 all-heuristic
four-seat games on 3 new lineups of four precons, each from four different
Commander sets, none used by judged70 or judged71. Table *t* (1–3) played
8 games at seeds 7272000 + 100·*t* + *g*, *g* = 0–7 (`--rotate --lockstep
--block-grace 0 --decision-log --decision-log-mode all`, turn budget 40,
`GOMAXPROCS=1`). Decks come from the `work/s82-cards` dump, with its 35
`reversible_card` printings flattened to their front face and its
art-series rows dropped. There were 0 stalls and 0 draws.

| table | decks |
|---|---|
| T1 | lcc-explorers-of-the-deep, m3c-creative-energy, dsc-endless-punishment, blc-peace-offering |
| T2 | lcc-ahoy-mateys, mkc-blame-game, otc-grand-larceny, m3c-eldrazi-incursion |
| T3 | dsc-miracle-worker, blc-squirreled-away, mkc-deadly-disguise, lcc-veloci-ramp-tor |

**The sample.** judged46's weights and quota, drawn with
`random.Random(7272022 + t)`: 48 windows, 16 per table (3 target, 3
activate, 4 cast, 2 block, 2 attack, 1 pass, 1 choice). A window qualifies
with two or more distinct non-mana moves. The weights are ×4 for a seat
that lost, ×3 for rounds 4–10 and ×1.5 for three or more non-mana moves,
with at most one window per game and kind. Mulligans and trigger orders are
left out.

**The judging.** There were three blind passes, one per table. A sheet held
the board, the seat's hand, graveyards, commander damage, the stack, the
pending choice, the last 30 log lines, the moves without mana taps, and the
Oracle text of every card in view. It did not show the bot's pick. Each
disagreement was then reviewed against the rest of the turn's log.

- **Result:** 27 clear windows, 17 arguable and 4 trivial. **3 misses: 6.2%
  of all windows (Wilson 2.1–16.8). The bot agreed on 24 of 27 clear
  windows (88.9%, 71.9–96.1).**
- **The review** changed one blind clear call. `T1-04` became arguable:
  Wolfwillow Haven sacrificed for a 2/2 Wolf in round 9, in response to
  the bot's own Sol Ring. The judge's case rested on holding counter
  mana, but the bot still held Arcane Denial's mana after the Wolf.
  Two other notes, which changed no verdict:
  - `T2-03`: the judge counted a lethal swing that three blockers stop.
    Tapping Nelly Borca still did nothing, so the miss stands.
  - `T2-10`: the judge accepted Perception Bobblehead first, an
    agreement. The miss came later in that turn and is filed off the
    sample (below).

| window | kind | seed, table, round | issue |
|---|---|---|---|
| `judged-a8b4e0d2-966-s3` (`T1-05`) | activate | 7272104, T1, round 6 (blc-peace-offering) | #8100 (fixed on `-1`) |
| `judged-d4271053-510-s3` (`T2-01`) | target | 7272202, T2, round 4 (mkc-blame-game) | #8103 (known miss) |
| `judged-c55f4351-1442-s0` (`T2-03`) | target | 7272204, T2, round 8 (lcc-ahoy-mateys) | #7627 (known miss) |

- **#8100:** Whiptongue Hydra's "destroy all creatures with flying"
  declared only `Partial`, so the bot's Walking Ballista, which has no
  flying, read as dying anyway. Three seats in two games fired their
  counters at a face, and two Ballistas died to their own last ping.
  `Sweep.OnlyKeyword` and `Config.SweepOnlyKeyword` fix it.
- **#8103:** Summon: Yojimbo's chapter I exiled a 2/2 that the bot's own
  Redemption Arc goads (+4.15) over heuristic0's Sol Ring (+1.85) on
  round 4. A mana rock as a removal pick is priced at about one turn's
  mana.
- **#7627:** Merrow Reejerey's tap went to a vigilant Nelly Borca, an
  opponent the bot did not attack, on the bot's own turn. One of the
  three blockers in front of its swing was the pick.

**Off the sample.** The scan covered every card offered 10 or more times
and never used, plus the turn after each disagreement:
- **#8104 (new, fixed on `-2`):** Court of Locthwain was offered 20 times
  in two seat-games and never cast. Its "you become the monarch" row
  declared nothing.
- **#6610 (evidence):** seed 7272206, round 8. Gonti plus an animated
  Cactus Preserve was exactly lethal on heuristic1 at 10. The bot spent
  its mana on Perception Bobblehead and its activation instead.
- **#7916 (evidence):** Veiled Ascension's upkeep cloak declares nothing.
  It was offered 32 times and never cast.
- **The rest were symmetric, situational or arguable:**
  - Temple Bell (2,312 offers), Whisperwood Elemental, Riot Control and
    Rolling Hamsphere, as in judged70 and judged71.
  - Panharmonicon, Mirrormade, Access Denied (no spell worth five mana
    to counter), Savvy Hunter's Foods and Professional Face-Breaker's
    Treasure exile.

**In the suite.** judged72 adds 6 `judged` positions on
`feat/bot-r11-judged72-1`:
- **The three misses:** #8100's now passes; #8103's and #7627's are known
  misses.
- **Three agreements:**
  - `judged-38881c20-1773-s2` (T1-06): Walking Ballista's last two
    counters kill heuristic0 at 2.
  - `judged-c55f4351-1526-s0` (T2-06): at 2 life with Endbringer
    pinging, the Food over Mind Stone's card.
  - `judged-c6411b25-1465-s3` (T3-12): no chump with Bennie Bracks at 39
    life.

## The fix on `-1`: #8100

`Sweep.OnlyKeyword` (wire `only_keyword`, additive) names a keyword the
sweep's class must also have. Whiptongue Hydra, Whirlwind, Hurricane,
Squall, Squall Line, Windstorm, Silklash Spider, Spitting Spider,
Squallmonger, Rockcaster Platoon, Whirling Catapult, Ifh-Bíff Efreet,
Tumble and Hurly-Burly's second mode declare `flying`. Wind Shear and the
"without flying" sweeps are unchanged.
`Config.SweepOnlyKeyword` (`only_keyword_sweep.go`; off is
`heuristic-without:SweepOnlyKeyword`) has `sweepRemoves` (the stack
reader behind dying anyway) and `sweepShare` (the bot's own sweep's
price) spare a permanent without the keyword. A permanent with it is taken
whole rather than at the Partial share.

| measurement | result |
|---|---|
| `judged-a8b4e0d2-966-s3`, the frozen view stamped with `only_keyword` as the server now sends it | the bot passes; with the switch off it pings (`suite/issue8100_test.go`) |
| unit tests (`only_keyword_sweep_test.go`) | a Giant without flying is kept under Whirlwind and one with flying is sacrificed to Viscera Seer; off, both are kept |
| head to head, on vs off, T1's lineup (Whiptongue and two Walking Ballistas), seeds 7272600–615, both seatings, lockstep, `--block-grace 0`, turn budget 40, `GOMAXPROCS=1` | on 15 / 32, 46.9% (Wilson 30.9–63.6). Deals the same policy won in both seatings: on 0, off 1. 0 draws, 0 stalls. Noise |
| `boteval strength --seeds 4` (curated tables) against the pin | on and off identical: 16 / 24 (66.7%, 46.7–82.0%), Elo +120, pairs 5 / 1 / 6 split, 0 stalls. That matches develop as judged71 measured it. The curated tables play no flying-only sweep |
| strength suite | 2593 / 2810 → 2597 / 2816 (pin 847 → 849). judged72's 6 positions: 4 pass and 2 are known misses (#8103, #7627). No new miss |

Kept because it removes a clearly wrong decision, with no regression in
games or the suite.
