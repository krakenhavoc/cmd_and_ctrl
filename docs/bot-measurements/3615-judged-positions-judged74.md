# Judged positions, judged74 (#3615, S75)

judged72's method on develop `a3a4617b7` (roll-up 84). 24 all-heuristic
four-seat games on 3 new lineups of four precons, each from four different
Commander sets. No lineup was used by judged70, judged71 or judged72. Table
*t* (1–3) played 8 games at seeds 7474000 + 100·*t* + *g*, *g* = 0–7
(`--rotate --lockstep --block-grace 0 --decision-log --decision-log-mode
all`, turn budget 40, `GOMAXPROCS=1`). Decks come from the `work/s82-cards`
dump, with its 35 `reversible_card` printings flattened to their front face
and its art-series rows dropped. There were 0 stalls and 0 draws.

| table | decks |
|---|---|
| T1 | blc-family-matters, dsc-jump-scare, m3c-graveyard-overdrive, otc-desert-bloom |
| T2 | mkc-revenant-recon, lcc-explorers-of-the-deep, blc-animated-army, m3c-tricky-terrain |
| T3 | mkc-deep-clue-sea, lcc-ahoy-mateys, dsc-death-toll, m3c-creative-energy |

**The sample.** judged46's weights and quota, drawn with
`random.Random(7474022 + t)`: 48 windows, 16 per table (3 target, 3
activate, 4 cast, 2 block, 2 attack, 1 pass, 1 choice). A window qualifies
with two or more distinct non-mana moves. The weights are ×4 for a seat
that lost, ×3 for rounds 4–10 and ×1.5 for three or more non-mana moves,
with at most one window per game and kind. Mulligans and trigger orders are
left out.

**The judging.** There were three blind passes, one per table. A sheet held
the board, the seat's hand, graveyards, commander damage, the stack, the
pending choice, the last 30 log lines, the moves without mana taps, and the
Oracle text of every card in view. It did not show the bot's pick. Each
disagreement was then reviewed against the rest of the game's log.

- **Result:** 15 clear windows, 27 arguable and 6 trivial. **2 misses: 4.2%
  of all windows (Wilson 1.2–14.0). The bot agreed on 13 of 15 clear
  windows (86.7%, 62.1–96.3).** T1 judged only 3 windows clear, all
  agreements.
- **The review** kept both misses. Five arguable windows differed from the
  judge's picks (T1-07, T1-08, T2-01, T2-08, T2-15); none was a clear call.

| window | kind | seed, table, round | issue |
|---|---|---|---|
| `judged-8e410fd4-1052-s1` (`T2-05`) | cast | 7474205, T2, round 6 (mkc-revenant-recon) | #8130 (new, fixed on `-1`) |
| `judged-ea0a9fdb-1166-s2` (`T3-15`) | attack | 7474307, T3, round 6 (m3c-creative-energy) | #7640 (evidence, known miss) |

- **#8130:** the bot was at 16 life, the table's lowest. Deadly Tempest
  would destroy Hakbal and Omo (two commanders), Evercoat Ursine, Rampant
  Frogantua and Incubation Druid, at the cost of the bot's own Mirko and
  Myr Retriever. The bot cast Necromancy on a Haywire Mite (+0.90)
  instead, and lost the game. The board price was +3.83. #6658's flat
  wipe reserve took 3.00 (the opponents held 7, 6 and 4 cards) and the
  card leaving hand took 1.20, so the wipe came to −0.37.
- **#7640:** at 9 life Satya, Aetherflux Genius (menace) stayed home,
  though no opponent had two untapped creatures to block it. Its attack
  would copy the attacking Pyrogoyf, setting off both Pyrogoyfs for 5
  each. It then blocked nothing: the next attack was a deathtouch Ooze and
  two fliers. The bot took 5 and died the round after.

**Off the sample.** The scan covered every card offered 10 or more times
and never used:
- **Thunderherd Migration** (52 offers, +0.10 against Rampant Growth's
  +0.80) is right. Its seat's hand held only lands and a Mind Stone, so it
  wanted no more mana, and the ramp premium is zero.
- **Thrill of Possibility** (250 offers in two seats) was always priced
  below zero for the card it discards: Coram, Anger, Elemental Eruption,
  Mass Mutiny. That is arguable, and its discard pick is #7242.
- **The rest were symmetric, situational or arguable:** Temple Bell (337
  offers), Rolling Hamsphere, Infested Thrinax's flash, Filigree Racer,
  Enhanced Surveillance's exile, Fertilid, Tangletrove Kelp, Follow the
  Bodies, Squirrel Mob, Martial Coup (#8025's floor) and Hour of Promise.

**In the suite.** judged74 adds 5 `judged` positions on
`feat/bot-r11-judged74-1`:
- **The two misses:** #8130's now passes; #7640's is a known miss.
- **Three agreements:**
  - `judged-1353a7ef-1690-s1` (T3-02): crew Skysovereign for the lethal
    swing.
  - `judged-b01dc92a-764-s1` (T2-10): Hydra Broodmaster blocks and kills
    Tireless Tracker for free.
  - `judged-6490ba76-641-s2` (T3-08): Loran's destroy takes Mystic Forge.

## The fix on `-1`: #8130

`Config.WipeReserveUnderPressure` (`wipe_reserve_pressure.go`; off is
`heuristic-without:WipeReserveUnderPressure`) scales #6658's reserve by
min(1, 2·(1 − P/life)), floored at zero. P is the power of the opponents'
creatures that the sweep removes whole, and life is the bot's. These are
the creatures `sweepStopsKillValue` counts: no partial sweep, no
attacking-creatures sweep, nothing spared or saved for free. The reserve
stays whole while that board threatens less than half the bot's life, and
is gone once it threatens all of it. Deadly Tempest's 14 power at 16 life
keeps a quarter, so the wipe is +1.88.

The first try, a plain 1 − P/life, also cast `judged-d33b07ff-591-s1`'s
turn-3 Day of Judgment on a 1/1 and a 3/2. Its board price is +4.38 today,
so a tenth off the reserve takes it over the bar. The factor of 2 leaves
that window whole.

| measurement | result |
|---|---|
| `judged-8e410fd4-1052-s1` | the bot casts Deadly Tempest (+1.88); with the switch off it casts Necromancy (`suite/issue8130_test.go`) |
| unit tests (`wipe_reserve_pressure_internal_test.go`) | 14 power at 16 life keeps 0.25 of the reserve, 1 with the switch off; `judged-d33b07ff-591-s1`'s 4 power at 40 life keeps 1, and the bot still waits. `sweep_stops_kill_test.go` turns the switch off, so it still shows #8077's switch alone |
| head to head, on vs off, two wipe tables (mkc-revenant-recon, mkc-deadly-disguise, dsc-endless-punishment, dsc-miracle-worker at seeds 7474600–615; dsc-death-toll, otc-most-wanted, lcc-veloci-ramp-tor, m3c-creative-energy at 7474700–715), both seatings, lockstep, `--block-grace 0`, turn budget 40, `GOMAXPROCS=1` | on 32 / 64, 50.0% (Wilson 38.1–61.9). Deals the same policy won in both seatings: on 0, off 0. 28 of the 32 deals played the same game in both seatings, so the switch changed 4. 0 draws, 0 stalls. Noise |
| `boteval strength --seeds 4` (curated tables) against the pin | on 16 / 24 (66.7%, 46.7–82.0%), Elo +120; off 14 / 24 (58.3%, 38.8–75.5%), Elo +58. 0 stalls. Noise: 24 games |
| strength suite | 2832 positions, 2613 pass (92%), 219 known misses, 0 new misses; the pin passes 858. judged74's 5 positions: 4 pass, and `judged-ea0a9fdb-1166-s2` is a known miss (#7640) |

Kept because it removes a clearly wrong decision, with no regression in
games or the suite.

`feat/bot-r11-bot88-2` (#8078, queued) charges a creature cast with the
body that the bot's own castable wipe would take, once that wipe is priced
at 4.0 or more. A higher wipe price under pressure can reach that floor
more often. This branch merges cleanly with the queued bot94-1, bot94-2,
bot95-1, bot95-2 and bot96-1. bot88-2 conflicts in `heuristic.go` with
develop's own bot88-1, not with this branch.

**Not done this round:**
- #7640's Satya window needs the attack planner to price an unblockable
  attack and its trigger against a blocker that protects nothing. That
  issue's open positions are waiting on a design decision.
- There was no second clear class to fix: both misses are above.
