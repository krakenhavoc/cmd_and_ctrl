# Judged positions, judged103 (#3615, S75)

24 all-heuristic four-seat Commander games on develop `7a5b0cf71`. They were
judged on **mid-game decisions in rounds 5–9**: main-phase casts and their
order against the land drop, holds for the end step, and attacks. Table *t*
(1–3) played 8 games at seeds 10300000 + 100·*t* + *g*, *g* = 0–7
(`--rotate --lockstep --block-grace 0 --decision-log --decision-log-mode all
--oracle-text`, turn budget 40, `GOMAXPROCS=1`). No earlier round used
1030xxxx. Decks came from the `work/s82-cards` dump, with its
`reversible_card` printings flattened to their front face, its art-series
rows dropped and its doubled `X // X` names cut. There were 0 stalls and 0
draws.

| table | decks |
|---|---|
| T1 | azorius-counters, izzet-spellslinger, dimir-ninjas, orzhov-aristocrats |
| T2 | group-hug, mardu-vampires, lcc-blood-rites, otc-grand-larceny |
| T3 | m3c-creative-energy, mkc-blame-game, dsc-endless-punishment, lcc-explorers-of-the-deep |

## The scans

- **Casts before a same-turn land drop.** A script found 71 own-turn casts
  made while a land drop was on offer, with that land played later in the
  same turn. Most were paid in full by lands that were already untapped,
  or the land entered tapped (Path of Ancestry), or the cast was a cantrip
  that might find a better land (Ponder, Preordain). **Two spent a
  Treasure the land would have paid for.** That miss is **#8642**, below.
- **Passes with a cast priced above 3 on offer** (rounds 5–9, own main
  phase, stack empty): 7. Five held the cast for the second main phase
  because the policy read the swing as killing a seat. Two held Incubation Druid's
  Adapt for the last main phase, and Hakbal was cast in that window
  instead.
- **Attacks.** Five declare-attackers windows had an untapped creature with
  power 3 or more, a seat with no untapped blockers, and no attack. One
  offered no attack at the seat on 1 life at all (10300305, round 8). The
  other four kept a lone big creature home as a blocker at 17–25 life, which
  is arguable, so I filed nothing.
- **Read by hand:** the main phases of rounds 5–9 in one game per table.
  Flash creatures held for the end step used the mana they held, and the
  wipes went off when they took more than they cost. I found no other clear
  miss.

| window | kind | seed, table, round | issue |
|---|---|---|---|
| seat 0, Dragonlord Ojutai | cast order | 10300100, T1, round 5 | #8642 (fixed) |
| seat 1, Blaster Hulk | cast order | 10300305, T3, round 5 | #8642 (fixed) |

- **#8642:** a cast priced above the land drop (a commander at +9.76,
  Blaster Hulk at +10.83, against the land at +8.03 and +8.04) went first.
  The untapped lands didn't pay for it, so a Treasure was sacrificed, and
  the land was played right after.
  - Ojutai: four lands and two Treasures, then an Island. With the Island
    first, five lands pay and both Treasures stay.
  - Blaster Hulk: four lands, Arcane Signet and two Treasures that make two
    mana each under Goldspan Dragon, then a Plains. With the Plains first,
    one Treasure is left.

  `Config.LandBeforeOneShotMana` (`land_saves_one_shot.go`) handles this.
  In the bot's own main phase, a cast whose cost its repeatable mana
  (`manaAvailable`) can't pay is replaced by the best land drop that enters
  untapped, adds mana and is priced above the bar. The cast is decided again
  in the next window. The cast stays first when a landfall payoff is on
  offer (as `FetchBeforeCasts` keeps it), when the cast discards or
  otherwise spends that land, and when the bot has no one-shot mana. X
  spells stay `LandBeforeX`'s.

## Measured

Branch `feat/bot-r11-judged103-1`, #8642. For the head to head, two seats
had the switch on and two had it off (`heuristic-without:LandBeforeOneShotMana`).
Each deal was played in both seatings, with the round's settings and no
decision log. Table A is T3. Table B is lcc-ahoy-mateys, otc-grand-larceny,
izzet-spellslinger and azorius-counters, which hold the most Treasure makers.

| measurement | result |
|---|---|
| `TestLandPaysInPlaceOfATreasure8642` | four lands and two Treasures: the Mountain goes before the five-drop. With the switch off, the five-drop goes first |
| `TestLandWaitsOnlyWhenATreasureWouldPay8642` | with five lands, or with no Treasure, the decision is the switch-off one |
| `TestLandfallPayoffKeepsTheCastFirst8642` | with a landfall payoff on offer, the decision is the switch-off one |
| T1 and T3 again with the fix, decision log on (16 games) | it fired at exactly the two windows above, and no Treasure went to a cast made before that turn's land drop. 10300100 ended in round 9 instead of round 10 |
| head to head, A (seeds 10310100–123) | on 23 / 48, 47.9% (Wilson 34.5–61.7). Won both seatings: on 0, off 1, split 23 |
| head to head, B (seeds 10310200–223) | on 24 / 48, 50.0% (Wilson 36.4–63.6). Won both seatings: on 0, off 0, split 24 |
| head to head, both | **on 47 / 96, 49.0% (Wilson 39.2–58.8)**. Won both seatings: on 0, off 1, split 47. 0 stalls |
| `boteval strength --tables curated --seeds 4` against the pin `7f9090ce8b6f` | 14 / 24 (58.3%, 38.8–75.5), Elo +58. Identical to develop `7a5b0cf71` game for game (24 of 24) |
| strength suite | 2756 / 2952 on develop and with the fix, 0 new misses |

The games are noise, as expected: the switch fires about once in eight games.
The one deal the switch-off seats won in both seatings was 10310101. I
replayed it with the decision log: the switch fired once there, in seat 3
of the second seating. The Mountain went before Demonic Covenant, and the
Treasure was kept. That seat lost to an off seat, which says nothing about
the switch. The fix removes a clearly wrong ordering, and nothing in the
games or the suite regressed. `go test` passes for `aiseat/...`,
`botarena`, `cmd/boteval` and `docsguard`. `go vet` is clean, and
golangci-lint reports 0 issues on `aiseat/heuristic`. Local Go 1.27.5.

- **Left alone, as my prompt says:** #8228, #7924, #7915, #8348, #8088,
  #7961, #7699, #7912, #8237, #8251, #8178, #8170, #6536, #6537, #7358,
  #8243 and #8085; Luke's open PRs #8639, #8637, #8632 and #8626 and their
  issues (#8623, #8625, #8474, #8617); and any question-labelled or claimed
  issue.
