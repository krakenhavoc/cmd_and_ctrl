# Judged positions, judged75 (#3615, S75)

judged72's method on develop `49b0a01a8` (roll-up 85). 24 all-heuristic
four-seat games on 3 new lineups of four precons, each from four different
Commander sets. No lineup was used by judged70–74. Table *t* (1–3) played
8 games at seeds 7575000 + 100·*t* + *g*, *g* = 0–7 (`--rotate --lockstep
--block-grace 0 --decision-log --decision-log-mode all`, turn budget 40,
`GOMAXPROCS=1`). Decks come from the `work/s82-cards` dump, with its 35
`reversible_card` printings flattened to their front face and its
art-series rows dropped. There were 0 stalls and 0 draws. One game (seed
7575100) hit the decision log's 256 MiB cap, so its later windows were
not in the pool.

| table | decks |
|---|---|
| T1 | otc-grand-larceny, dsc-endless-punishment, lcc-blood-rites, m3c-creative-energy |
| T2 | blc-peace-offering, mkc-deep-clue-sea, otc-quick-draw, m3c-graveyard-overdrive |
| T3 | lcc-veloci-ramp-tor, dsc-death-toll, mkc-blame-game, blc-animated-army |

**The sample.** judged46's weights and quota, drawn with
`random.Random(7575022 + t)`: 48 windows, 16 per table (3 target, 3
activate, 4 cast, 2 block, 2 attack, 1 pass, 1 choice). A window qualifies
with two or more distinct non-mana moves. The weights are ×4 for a seat
that lost, ×3 for rounds 4–10 and ×1.5 for three or more non-mana moves,
with at most one window per game and kind. Mulligans and trigger orders are
left out.

**The judging.** There were three blind passes, one per table. Each sheet
held the board, the seat's hand, the graveyards, commander damage, the
stack, the last 30 log lines, the moves without mana taps, and the Oracle
text of every card in view. It did not show the bot's pick. Each
disagreement was then reviewed against the rest of the game's log.

- **Result:** 25 clear windows, 18 arguable and 5 trivial. **1 miss: 2.1%
  of all windows (Wilson 0.4–10.9). The bot agreed on 24 of 25 clear
  windows (96.0%, 80.5–99.3).**
- **The review** changed one blind call. `T1-10` (seed 7575106, round 6)
  was a clear miss: Forger's Foundry over Slither Blade beside Orochi
  Soul-Reaver and an unblocked Thieving Skydiver. The judge read the
  Foundry as leaving too little for ninjutsu {3}{B}. But the Foundry taps
  the turn it enters, so four mana stays open. The window is arguable.
  The miss is the next window of the same turn (below, #8146).

| window | kind | seed, table, round | issue |
|---|---|---|---|
| `judged-6071f30e-1552-s0` (`T3-03`) | target | 7575306, T3, round 8 (mkc-blame-game) | #8147 (new, fixed on `-2`) |
| `judged-62e97aa1-918-s2` (after `T1-10`) | cast | 7575106, T1, round 6 (otc-grand-larceny) | #8146 (new, fixed on `-1`) |

- **#8147:** in its own upkeep, the bot paid {3} for Laser Screwdriver's
  goad (+4.90) before its draw. The main phase then cast only Seal of
  Cleansing and Immortal Obligation, with Gisela, Blade of Goldnight
  castable in hand. The stack held two of the bot's own legacy "goad —
  the goad ends" triggers. They list the creatures they name as
  `Targets`, so `pastTriggers` (#6719) read a stack with something to
  answer, and `ActivationsWaitForMain` held nothing. The next round's
  upkeep did the same: the Screwdriver tapped an opponent's Arcane Signet
  (+1.98) under the same two triggers.
- **#8146:** after Forger's Foundry the bot cast Slither Blade. That left
  three mana beside Orochi's ninjutsu {3}{B}, so the Skydiver hit alone.
  The next round it cast Arvinox and attacked the same way, again with no
  mana for the swap. `HoldNinjas` (#6879) keeps the Ninja in hand, but
  not the mana for it.

**Off the sample.** The scan covered every card offered 10 or more times
and never used. Nothing in it is a clear miss.
- **Situational:** Ghostly Pilferer's discard (454 offers), Temple Bell,
  Aethergeode Miner's blink, Rolling Hamsphere, Whisperwood Elemental,
  Enhanced Surveillance's exile, Shifting Ceratops' grants, Resculpt (held
  as an answer) and Crackling Spellslinger.
- **Sakura-Tribe Elder:** never cast in 12 offers, in two seat-games.
  Each time a bigger cast or a plan took the mana: The Eldest Reborn,
  Convert to Slime, Old Stickfingers for X=16, Conduit of Worlds.

**In the suite.** judged75 adds 6 `judged` positions:
- **On `-1`:**
  - The #8146 miss `judged-62e97aa1-918-s2`, now passing.
  - Its guard, the sampled window before it, `judged-62e97aa1-903-s2`:
    hard-casting Orochi is the one wrong move.
  - Three agreements:
    - `judged-00dde522-1107-s0` (T2-07): Akroma's Vengeance at 5 life.
    - `judged-e3c249b7-1997-s3` (T1-11): Kinjalli's Sunwing chumps
      Archon of Cruelty at 11.
    - `judged-85fcf82a-1159-s2` (T3-05): Sakura-Tribe Elder is
      sacrificed after it blocks Pantlaza.
- **On `-2`:** the #8147 miss `judged-6071f30e-1552-s0`, now passing.

## The fix on `-1`: #8146

`Config.NinjutsuKeepsMana` (`ninja_hold.go`; off is
`heuristic-without:NinjutsuKeepsMana`) extends `holdsNinja` to the mana.
It applies in the bot's own first main phase, while `HoldNinjas` holds a
Ninja's cast for this turn's ninjutsu. There, any other cast that leaves
too little for the cheapest held ninjutsu waits for after combat. A
noncreature artifact's own mana row counts toward it. That is why the
Foundry is still cast in the window before. A creature with haste is not
held, and nothing is held when no attacker gets through. The second main
phase offers the same cast with the same mana.

| measurement | result |
|---|---|
| `judged-62e97aa1-918-s2` | the bot passes with four mana open; with the switch off it casts Slither Blade (`suite/issue8146_test.go`) |
| guard `judged-62e97aa1-903-s2` | Forger's Foundry is still cast, switch on or off |
| head to head, on vs off: otc-grand-larceny, dsc-endless-punishment, lcc-blood-rites, m3c-creative-energy at seeds 7575600–615; otc-most-wanted, mkc-deep-clue-sea, blc-family-matters, m3c-tricky-terrain at 7575700–715; both seatings, lockstep, `--block-grace 0`, turn budget 40, `GOMAXPROCS=1` | on 33 / 64, 51.6% (Wilson 39.6–63.4). Deals the same policy won in both seatings: on 1, off 0. 28 of the 32 deals played the same game in both seatings, so the switch changed 4. 0 draws, 0 stalls. Noise |
| `boteval strength --seeds 4` (curated tables) against the pin | on 14 / 24 (58.3%, 38.8–75.5%), Elo +58; off 14 / 24, the same. 0 stalls. Noise: 24 games |
| strength suite | 2833 positions, 2616 pass (92%), 217 known misses, 0 new misses; the pin passes 859 |

## The fix on `-2`: #8147

`Config.WaitPastGoadEnds` (`waitmain.go`; off is
`heuristic-without:WaitPastGoadEnds`) makes `pastTriggers` read the
legacy "goad — the goad ends" trigger (`endsOnlyExpiredGoads`,
`goad_ends.go`, #7535) as a trigger that targets nothing. The creatures
it lists are no targets (CR 115.1), and it does nothing. A real targeted
trigger beside it still opens the window
(`wait_past_goad_ends_test.go`).

| measurement | result |
|---|---|
| `judged-6071f30e-1552-s0` | the bot passes in its upkeep; with the switch off it goads (`suite/issue8147_test.go`). The round-9 Arcane Signet tap also waits |
| head to head, on vs off: mkc-blame-game, lcc-veloci-ramp-tor, dsc-death-toll, blc-animated-army at seeds 7575600–615; mkc-blame-game, otc-grand-larceny, m3c-creative-energy, blc-peace-offering at 7575700–715; both seatings, lockstep, `--block-grace 0`, turn budget 40, `GOMAXPROCS=1` | on 33 / 64, 51.6% (Wilson 39.6–63.4). Deals the same policy won in both seatings: on 2, off 1. 27 of the 32 deals played the same game in both seatings, so the switch changed 5. 0 draws, 0 stalls. Noise |
| `boteval strength --seeds 4` (curated tables) against the pin | on 14 / 24 (58.3%, 38.8–75.5%), Elo +58; off 14 / 24, the same. 0 stalls. Noise: 24 games |
| strength suite | 2829 positions on `-2` alone, 2612 pass (92%), 217 known misses, 0 new misses; the pin passes 855 |

Each fix is kept because it removes a clearly wrong decision with no
regression in games or the suite.

**Not done this round:**
- A third fix: no other class met the bar.
- The pin's agreement on the clear windows.
