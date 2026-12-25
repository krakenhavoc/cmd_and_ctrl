# Judged positions, judged77 (#3615, S75)

judged76's method on develop `4b7e45a1b` (roll-up 90). 24 all-heuristic
four-seat games on 3 new lineups of four precons, each from four different
Commander sets. No lineup shares more than two decks with any lineup of
judged70–76, and no deck is on two of the three tables. Table *t* (1–3)
played 8 games at seeds 7777000 + 100·*t* + *g*, *g* = 0–7 (`--rotate
--lockstep --block-grace 0 --decision-log --decision-log-mode all
--oracle-text`, turn budget 40, `GOMAXPROCS=1`). Decks come from the
`work/s82-cards` dump, with its 35 `reversible_card` printings flattened to
their front face and its 2,411 art-series rows dropped. There were 0 stalls
and 0 draws. One game (seed 7777107) hit the decision log's 256 MiB cap, so
its last windows were not in the pool.

| table | decks |
|---|---|
| T1 | mkc-revenant-recon, otc-quick-draw, blc-family-matters, lcc-explorers-of-the-deep |
| T2 | m3c-graveyard-overdrive, lcc-blood-rites, blc-animated-army, mkc-deep-clue-sea |
| T3 | m3c-tricky-terrain, dsc-death-toll, blc-peace-offering, mkc-deadly-disguise |

**The sample.** judged46's weights and quota, drawn with
`random.Random(7777022 + t)`: 48 windows, 16 per table (3 target, 3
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

- **Result:** 20 clear windows, 26 arguable and 2 trivial. **1 miss: 2.1%
  of all windows (Wilson 0.4–10.9). The bot agreed on 19 of 20 clear
  windows (95.0%, 76.4–99.1).**
- **The review** changed three blind calls, each a clear miss before it:
  - `T2-04` (seed 7777204, round 7) → arguable. Domri's +1 came before
    Karn's +1, and the judge wanted Karn's. The bot fired Karn's +1 in the
    next window, so both walkers went up and the order didn't matter.
  - `T3-03` (seed 7777300, round 11) → trivial. Labyrinth of Skophos
    removed the blocking Rendmaw from combat, and the judge wanted the
    attacking Bird removed instead. Either way the Bird is a blocked
    creature with no blocker, so it deals no damage, takes none and lives.
  - `T3-08` (seed 7777302, round 4) → arguable. The judge read Kodama's
    Reach as also giving that turn's land drop, but the seat had already
    played its land. Reach then puts down one tapped land, against Omo, the
    3-mana commander, on 3 lands.

| window | kind | seed, table, round | issue |
|---|---|---|---|
| `judged-4572feac-1029-s1` (`T3-05`) | activate | 7777300, T3, round 6 (dsc-death-toll) | #8251 (new, tier 3, not fixed) |

- **#8251:** at 29 life, with Winter, Cynical Opportunist about to attack
  (it mills three), the bot sacrificed Commander's Sphere for a card
  (+0.70) over Polluted Cistern ({1}{B}: each opponent loses 1 life per card
  type milled). The Cistern is priced +0.00. A Room in hand projects no
  ability rows, because every door's trigger is gated by `DoorUnlocked` and
  no door is unlocked in hand, so the heuristic sees an enchantment that
  does nothing. In the 24 games Polluted Cistern was offered 51 times and
  never cast. Dim Oubliette was offered 34 times and cast once. The fix
  crosses the engine's row projection, the wire and the heuristic.

**Off the sample.** The scan covered every card offered 10 or more times
and never used.
- **Rolling Hamsphere's crew** (533 offers in 3 games, 0 crews): #8240
  (new, fixed on `-1`, below).
- **Deadly Dispute** (offered with 20 different sacrifices, never cast):
  situational. In the windows probed the hand held eight cards, so its two
  draws would be discarded at cleanup (`PriceDrawRoom`), and Sol Ring at 12
  lands is a spare rock.
- **Situational, no clear miss:** Temple Bell, Enhanced Surveillance's
  exile, Umbral Collar Zealot's and Viscera Seer's sacrifices, Professional
  Face-Breaker, Kaza, Magus of the Candelabra (no net mana), Pile On, Reality
  Shift, Commit and the other held removal, Mana Reflection (+2.30 against
  a +4.92 creature), Deadbridge Chant (+3.00, behind the turn plan), Follow
  the Bodies and Fungus Frolic.
- **Already filed:** Mimic Vat (#8194) and Radical Idea's jump-start
  (#7983).

**In the suite.** judged77 adds 5 `judged` positions:
- **On `-1`:**
  - The #8240 position `judged-5159682b-1255-s2`, now passing. It comes
    from seed 7777304 replayed with the Hamsphere's trigger declared; the
    game is the same move for move up to that window.
  - The #8251 miss `judged-4572feac-1029-s1`, with a known-miss file.
  - Three agreements:
    - `judged-1da399d8-1465-s2` (T3-09): Kodama's Reach before Ulvenwald
      Hydra.
    - `judged-563e7777-2184-s1` (T1-11): Watcher of Hours blocks the
      Scion of Calamity token.
    - `judged-d9ad1938-1047-s1` (T2-02): Walking Ballista finishes
      Final-Word Phantom.

## The fix on `-1`: #8240

`Config.CrewCountsAttackTriggers` (`crew_attack.go`'s `crewAttackTriggers`;
off is `heuristic-without:CrewCountsAttackTriggers`). #6663's crew price is
`attackGivenUp`, which is `attackValue` alone. `decideAttack` adds an
attacker's declared attack triggers (`attackTriggerValue`, #6795), but only
once the Vehicle is a creature, so a crew never counted them. The crew now
adds `attackTriggerValue` for the crewed Vehicle, at the opponent its
attack is worth the most against. Rolling Hamsphere's attack trigger
declares `Fires: self_attacks` and its three 1/1 Hamsters; its X damage
declares nothing.

Crew uses the stack, and the Vehicle is not a creature until the crew
resolves. In the first replay the bot crewed three times in a row and
tapped three crews' worth of creatures. With the switch on, a crew of the
bot's own that is still on the stack (`rowOnStack`) is worth nothing more.

| measurement | result |
|---|---|
| `judged-5159682b-1255-s2` | the bot crews with Squirrel Mob (+4.05); with the switch off it passes, as on develop (`suite/issue8240_test.go`, `crew_attack_triggers_internal_test.go`). With the crew already on the stack it does not crew again |
| replay of seed 7777304 | one crew in round 7, then "Attack heuristic0 with Rolling Hamsphere (attack triggers +4.35)" |
| head to head, on vs off: m3c-tricky-terrain, dsc-death-toll, blc-peace-offering, mkc-deadly-disguise at seeds 7777600–615; blc-animated-army, otc-most-wanted, lcc-veloci-ramp-tor, blc-squirreled-away at 7777700–715; both seatings, `--rotate --lockstep --block-grace 0`, turn budget 40, `GOMAXPROCS=1` | on 33 / 64, 51.6% (Wilson 39.6–63.4). Deals the same policy won in both seatings: on 1, off 0. 31 of the 32 deals had the same winner and length in both seatings. 0 draws, 0 stalls. Noise |
| `boteval strength --seeds 4` (curated tables) against the pin | on 15 / 24 (62.5%, 42.7–78.8%), Elo +89; off 15 / 24, identical game by game (all 24 game records equal). 0 stalls. Noise: 24 games |
| strength suite | 2853 positions, 2634 pass (92%), 219 known misses (#8251's is the new one), 0 new misses; the pin passes 867. Develop is 2630 / 2849, pin 864. Rebased on roll-up 92 (`1440797d8`): 2648 / 2861, pin 874, 0 new misses |

The fix is kept because it removes a clearly wrong decision with no
regression in games or the suite.

**Not done this round:**
- #8251, the round's one clear miss: tier 3, filed with the evidence.
- Declaring the other catalog Vehicles' attack triggers. Most of the
  Vehicles with a "whenever this attacks" trigger declare none, so the crew
  price still can't see theirs.
- The pin's agreement on the clear windows.
