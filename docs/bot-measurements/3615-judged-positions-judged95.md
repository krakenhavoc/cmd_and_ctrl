# Judged games, judged95: mana use and sequencing (#3615, S75)

18 all-heuristic four-seat games on develop `aedf32e47` (roll-up 114),
judged turn by turn on mana use and sequencing. That covers land order,
ramp, holding mana up, casting order and the auto-tapper's choices.
Table *t* (1–3) played 6 games at seeds 9510000 + 100·*t* + *g*, *g* =
0–5 (`--rotate --lockstep --block-grace 0 --decision-log
--decision-log-mode all --oracle-text`, turn budget 40, `GOMAXPROCS=1`).
Decks came from the `work/s82-cards` dump. Its 35 `reversible_card`
printings were flattened to their front face, and its 2,411 art-series
rows were dropped. There were 0 stalls and 0 draws, and games ran 9 to 21
rounds. Four decision logs hit the 256 MiB cap late in the game.

| table | decks |
|---|---|
| T1 | simic-ramp, lcc-veloci-ramp-tor, m3c-eldrazi-incursion, blc-squirreled-away |
| T2 | wubrg-dragons, otc-desert-bloom, mkc-deep-clue-sea, dsc-jump-scare |
| T3 | m3c-tricky-terrain, esper-control, lcc-ahoy-mateys, blc-peace-offering |

**How the games were read.** Rounds 1–6 of four games (one or two a
table) were read seat by seat, from the hand and the lands at the start
of each turn through every non-forced pick. Four scans then covered all
18 games:

- **Stranded mana:** 69 own turns ended with two or more sources untapped
  and a cast on offer. Nearly all were held instants. One case was
  Y'shtola under a tax of 2 (6 mana) beside a held Go for the Throat and a
  flash Archivist, which can't both fit in 7. Two were wipes held for a
  bigger board.
- **Holds:** 70 passes kept mana up "for an opponent's turn". 17 ended
  with the held card unused, and none of those is a clear miss on its own.
  Turn 2–4 holds over a rock are #8348's question, which waits on the
  owner.
- **Auto-tap:** 50 casts after which another card in hand no longer fit,
  though both fit before the cast. Most were the bot's own plan, a land
  drop after the cast, or a mana-model artefact of the scan. Two held up
  as real: #8505, fixed here, and #8513.
- **Cleanup discards:** 33 discards to hand size. 11 came with mana
  untapped. All but #8505's kept an instant up or had nothing castable.

| finding | seed, table, round, seat | issue |
|---|---|---|
| Delighted Halfling cast with the only Forest beside a held Krosan Grip | 9510102, T1, round 7, simic-ramp | #8505 (fixed) |
| The mana keep locks an Island for a held counter, so Elspeth spends every white source beside the held Swords to Plowshares | 9510300, T3, round 12, esper-control | #8513 (filed, tier 3) |

- **#8505:** simic-ramp cast Tatyova, keeping Forest, three Islands and
  Strip Mine for Krosan Grip and Counterspell. Then `rockBeforeHold`'s
  cleanup path cast Delighted Halfling "discarded at cleanup otherwise".
  The Forest, the only green, paid its {G}, so the Grip was stranded.
  Strip Mine then went on a Vernal Fen. The path checked a count, not
  colours (#7220 added the colour check only for a rock the cleanup
  would not discard). The count also took the Halfling's mana as made at
  once, though a creature can't tap the turn it enters (CR 302.6).
  `Config.CleanupRockKeepsHold` (`rock_hold_cleanup.go`) checks colours
  on that path too, and a creature without haste adds nothing to the
  count. Replayed with the change, seed 9510102 keeps Krosan Grip and
  Counterspell up through the turn and doesn't spend Strip Mine. The
  game runs 13 rounds instead of 10, and simic-ramp still wins.
- **#8513:** `newManaKeep` orders held instants cheapest first, so a tie
  falls back to hand order. An Offer You Can't Refuse took the one reserve
  Elspeth's cast could spare, though `holdUp` had chosen Swords. The keep
  runs when the moves are enumerated, before the decision, so it can't
  know which card the hold names. Filed for a design decision.

**Measured** (branch `feat/bot-r11-judged95-1`, #8505). On and off are
the same build with the switch on (`heuristic`) and off
(`heuristic-without:CleanupRockKeepsHold`).

| measurement | result |
|---|---|
| head to head, two chairs on against two off, both seatings, turn budget 40: simic-ramp, m3c-eldrazi-incursion, blc-squirreled-away, lcc-veloci-ramp-tor and simic-ramp, wubrg-dragons, esper-control, mkc-deep-clue-sea, seeds 9505000–015 | on won 32 / 64, **50.0% (Wilson 38.1–61.9)**, Elo +0, 0 stalls. All 32 deals split: the same deck won both seatings |
| `boteval strength --seeds 4` against the pin `7f9090ce8b6f` | 13 / 24, 54.2% (35.1–72.1), Elo +29, 0 stalls; **identical to develop `aedf32e47` game by game** (24 of 24, same winner and turn) |
| strength suite | 2718 / 2915 on the branch, 0 new misses. Develop's run read 2717 with one new miss, `judged-0ae95ca2-746-s2`, which passes 5 of 5 when run alone on either build |

The game results are noise, as expected for a window this rare. The fix
removes a clearly wrong decision, a hold broken by its own rock, and
the suite has no regression.

**Files.** `rock_hold_cleanup_test.go` has three tests: the colour case,
the summoning-sick count, and a Halfling that still fits beside the hold.
The first two fail with the switch off. The game's window isn't added to
the suite. The frozen view decides it only with the policy's memory from
the turns before and with the seat's decklist (ADR 0247), and a suite
position carries neither. A fresh policy casts Mulldrifter there instead.
