# Judged positions, judged79 (#3615, S75)

judged76's method on develop `c07379fcd` (#8257, after roll-up 92). 24
all-heuristic four-seat games on 3 new lineups of four precons, each from
four different Commander sets, with no deck on two tables. Table *t* (1–3)
played 8 games at seeds 7979000 + 100·*t* + *g*, *g* = 0–7 (`--rotate
--lockstep --block-grace 0 --decision-log --decision-log-mode all
--oracle-text`, turn budget 40, `GOMAXPROCS=1`), seeds no judged73–78
round used. Decks come from the `work/s82-cards` dump, with its 35
`reversible_card` printings flattened to their front face and its 2,411
art-series rows dropped. There were 0 stalls and 0 draws; games ran 8 to
19 rounds, median 13.

| table | decks |
|---|---|
| T1 | otc-desert-bloom, mkc-blame-game, lcc-ahoy-mateys, dsc-jump-scare |
| T2 | blc-squirreled-away, m3c-tricky-terrain, otc-grand-larceny, mkc-revenant-recon |
| T3 | dsc-miracle-worker, lcc-explorers-of-the-deep, blc-family-matters, m3c-creative-energy |

T1 and T3 hold four of the decks #8261 (#8244's check on a split card
declared by its whole name) refuses to load: `otc-desert-bloom`,
`dsc-jump-scare` and `dsc-miracle-worker`. They were dealt with a local,
uncommitted patch to `decks.checkOracleIDs` that looks the full name up
before the front face, as data94 did. It changes only the deck check.

**The sample.** judged46's weights and quota, drawn with
`random.Random(7979022 + t)`: 48 windows, 16 per table (3 target, 3
activate, 4 cast, 2 block, 2 attack, 1 pass, 1 choice). A window
qualifies with two or more distinct non-mana moves that are not all
passes (6017, 7335 and 4931 candidates). The weights are ×4 for a seat
that lost, ×3 for rounds 4–10 and ×1.5 for three or more non-mana moves,
with at most one window per game and kind. Mulligans and trigger orders
are left out.

**The judging.** There were three blind passes, one per table. Each sheet
held the board (tapped, attacking, counters, summoning sickness), the
seat's hand, the graveyards and exile, commander damage, the monarch, the
stack, the last 30 log lines, the moves without mana taps, and the Oracle
text of every card in view. It did not show the bot's pick. Each
disagreement was then reviewed against the rest of the game's log.

- **Result:** 23 clear windows, 24 arguable and 1 trivial. **1 miss:
  2.1% of all windows (Wilson 0.4–10.9). The bot agreed on 22 of 23 clear
  windows (95.7%, 79.0–99.2).** The blind passes had 24 clear windows and
  2 disagreements.
- **The review** changed one blind call. `T3-06` (seed 7979304, round 8)
  is arguable. Just after taking the monarch at 40 life, the bot made a
  1/1 flying Cat Bird with Skycat Sovereign. The judge would keep 3 mana
  for Riot Control on the opponents' turns, to keep the crown. A flying
  blocker also guards the crown, and the seat was at 40.

| window | kind | seed, table, round | issue |
|---|---|---|---|
| `judged-8aa58d29-1699-s1` (`T3-13`) | attack | 7979303, T3, round 10 (blc-family-matters) | #8267 (new, fixed on `-1`) |

- **#8267:** seven untapped 1/1 Soldiers, against the monarch's two
  untapped blockers (a 13/13 Genesis Hydra and a 5/5 Regal Behemoth), at
  34 life. The bot passed ("nothing worth doing"). Five connect and take
  the crown (CR 725.2), and Bident of Thassa draws for each hit. The
  crack-back of every opponent's creature at once was 29. #6640's whole
  swing (`attack_wide.go`) priced only the damage, and #7225's crown steal
  reaches only a single attacker already read as connecting. A first 1/1
  into two blockers never is.

**Off the sample.** The scan covered every card offered 10 or more times
and never used.
- **#8268** (new, fixed on `-2`): in seed 7979207 the `mkc-revenant-recon`
  seat held Ancient Stone Idol (+16.12, {10}) with ten lands for five
  rounds. Each turn, at begin combat, it activated Cemetery Reaper (+6.10,
  +4.65) or Phyrexian Reclamation, which left 7 mana. It then spent the
  rest in its second main phase on casts priced +0.40 to +1.90. The Idol
  was offered 45 times and never cast (`judged-4c1ca250-2147-s2`,
  `judged-4c1ca250-2505-s2`). #7084's `takeSpendsHeld` left a held flash
  card out, on the premise that the next window still casts it. #8200
  (merged) covered only the cast that replaces the main-phase hold's pass.
- **Situational:**
  - Enhanced Surveillance (1,017 offers), Temple Bell, Otepec
    Huntmaster's haste and Boros Reckoner's first strike.
  - Mirrormade (37, priced at its mana value), Multani (10, lost to "the
    swing kills" each time) and Notion Rain (31, behind the Idol's hold
    in 7979207).
  - Riot Control (151): no attack ever came while it was held.
  - Ainok Strike Leader's sacrifice (642): nothing it would have saved.
- **Already filed:** Thrill of Possibility (122) is #8232's and #7242's
  ground, and Rolling Hamsphere (152) is #8240's. Midnight Crusader
  Shuttle's crew (84) is one of the Vehicle attack triggers #8240 left.

**In the suite.** judged79 adds 7 `judged` positions:
- **On `-1`:**
  - The #8267 miss `judged-8aa58d29-1699-s1`, now passing.
  - Four agreements:
    - `judged-76e6fc2a-792-s3` (T3-01): Path to Exile on the Zegana that
      fights Cayth.
    - `judged-61dc3f55-1255-s0` (T2-03): Pile On at Squirrel Sovereign,
      the only target of a Rootcast Apprenticeship.
    - `judged-8a302598-1650-s3` (T1-13): hasty Ramirez at the seat with
      no untapped creature.
    - `judged-0f2bf02b-1113-s2` (T2-12): no block on a 6/6 Steelbane
      Hydra at 35 life.
- **On `-2`:** the #8268 windows `judged-4c1ca250-2147-s2` and
  `judged-4c1ca250-2505-s2`, now passing.

## The fix on `-1`: #8267

`Config.WideSwingTakesCrown` (`crown_wide.go`, one call in
`attack_wide.go`'s `wideValue`; off is
`heuristic-without:WideSwingTakesCrown`). A swing that is not lethal, with
damage through, adds CrownCards cards for each crown the defender holds,
as #7225 prices them.

| measurement | result |
|---|---|
| `judged-8aa58d29-1699-s1` | the bot swings at the monarch; with the switch off it passes, as in the game (`suite/issue8267_test.go`) |
| head to head, on vs off: lcc-explorers-of-the-deep, otc-grand-larceny, blc-family-matters, m3c-creative-energy at seeds 7979500–515; lcc-veloci-ramp-tor, otc-grand-larceny, mkc-deep-clue-sea, blc-animated-army at 7979600–615 (the three monarch decks); both seatings, rotation, lockstep, `--block-grace 0`, turn budget 40, `GOMAXPROCS=1` | on 32 / 64, 50.0% (Wilson 38.1–61.9). Deals the same policy won in both seatings: on 0, off 0. All 32 deals played the same game in both seatings: the switch changed none. 0 draws, 0 stalls. Noise |
| `boteval strength --seeds 4` (curated tables) against the pin | 15 / 24 (62.5%, Wilson 42.7–78.8%), Elo +89; pairs: the same policy won both seatings 5 times (current 4, pin 1), 7 split. 0 stalls. Develop scored 15 / 24, Elo +89 in judged77 and judged78. Noise: 24 games |
| strength suite | 2861 positions on `-1`, 2650 pass, 211 known misses, 0 new misses; the pin passes 875. Develop: 2645 / 2856 |

## The fix on `-2`: #8268

`Config.TakeKeepsFlashMana` (`flash_hold_take.go`, one call in
`heuristic.go`'s `decideGeneral` beside `takeSpendsHeld`; the field is in
`config_timing.go`; off is `heuristic-without:TakeKeepsFlashMana`). In the
bot's own turn, a take that would leave the flash card the window holds
uncastable waits, when `holdRemovalShare` of the held card's price is
worth more than the take. On an opponent's turn the take stands. The
first version also applied there, and it lost the end-step wipes of
`counted-sweep-1d55e848-1303-s3` and `counted-sweep-5b90cd0c-1019-s1`.

| measurement | result |
|---|---|
| `judged-4c1ca250-2147-s2`, `judged-4c1ca250-2505-s2` | the bot keeps the mana; with the switch off it activates Cemetery Reaper, as in the game (`suite/issue8268_test.go`) |
| head to head, on vs off: mkc-revenant-recon, m3c-tricky-terrain, otc-grand-larceny, blc-squirreled-away at seeds 7979700–715; mkc-revenant-recon, dsc-miracle-worker, lcc-blood-rites, otc-quick-draw at 7979800–815; both seatings, as above | on 32 / 64, 50.0% (Wilson 38.1–61.9). Deals the same policy won in both seatings: on 0, off 0. All 32 deals played the same game in both seatings. The Idol was cast 4 times in 187 offers on and 4 in 164 off. 0 draws, 0 stalls. Noise |
| `boteval strength --seeds 4` (curated tables) against the pin | 15 / 24 (62.5%, Wilson 42.7–78.8%), Elo +89, game for game the same as `-1`'s run (finishing order aside). 0 stalls. Noise: 24 games |
| strength suite | 2858 positions on `-2`, 2647 pass, 211 known misses, 0 new misses; the pin passes 873 |

Each fix is kept because it removes a clearly wrong decision with no
regression in games or the suite.

**Not done this round:**
- A third fix. Nothing else in the sample or the scan was a clear miss
  that isn't already filed.
- The pin's agreement on the clear windows.
