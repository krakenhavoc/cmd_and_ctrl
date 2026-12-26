# Judged positions, judged92 (#3615, S75)

judged88's method on develop `4a4ba2659` (roll-up 113), with the sample
held to the **opening turns**: rounds 1–4, mulligans included. 24
all-heuristic four-seat games on 3 new lineups of four precons, each from
four different Commander sets, with no deck on two tables and none from
judged88's tables. Table *t* (1–3) played 8 games at seeds 6292000 +
100·*t* + *g*, *g* = 0–7 (`--rotate --lockstep --block-grace 0
--decision-log --decision-log-mode all --oracle-text`, turn budget 40,
`GOMAXPROCS=1`). No earlier round used 6292xxx. Decks come from the
`work/s82-cards` dump, with its 35 `reversible_card` printings flattened
to their front face and its 2,411 art-series rows dropped. All twelve
decks loaded on develop with no local patch. There were 0 stalls and 0
draws, and games ran 9 to 16 rounds, median 13.

| table | decks |
|---|---|
| T1 | otc-desert-bloom, m3c-eldrazi-incursion, mkc-deadly-disguise, blc-animated-army |
| T2 | lcc-veloci-ramp-tor, dsc-miracle-worker, otc-grand-larceny, mkc-blame-game |
| T3 | blc-family-matters, m3c-tricky-terrain, dsc-endless-punishment, lcc-explorers-of-the-deep |

**The sample.** Only the deciding seat's own main phases in rounds 1–4
were in the pool, with an empty stack and two or more distinct non-mana
moves on offer (two different land drops count). 15 windows per table
were drawn with `random.Random(6292022 + t)`, 45 in all. Each sheet held
the deciding seat's hand and battlefield (tapped marked), the command
zone, life and library count, and the moves with the heuristic's prices.
Each was judged against the rest of the seat's turn and its next turn in
the log, with Oracle text from the dump.

- **Result:** 28 clear windows, 8 arguable and 9 trivial. **1 miss: 2.2%
  of all windows (Wilson 0.4–11.6). The bot agreed on 27 of 28 clear
  windows (96.4%, 82.3–99.4).**
- **Arguable, not counted:**
  - The 2-mana instant holds over a rock or a 4-drop on turns 2–4
    (Everflowing Chalice kicked once beside Abrade, Wilderness
    Reclamation beside Path to Exile). That's #8348's ramp-or-hold
    question, which waits on the owner.
  - Genesis Hydra for X=1 with the turn's last three mana (6292103 round
    4, 6292201 round 3). #8076's `XSearchWaits` holds a library search
    only when next turn's X is twice this one plus three, and here it was
    at most 3. Commander's Sphere was the other cast at +0.81.
  - Tireless Tracker cast after the land drop (6292301 round 3). Kiora's
    Follower could have untapped a Forest to pay for it before the land.
    The mana model doesn't count an untapper as mana.
- **Mulligans:** I read all 143 opening decisions. No clear miss. Every
  hand with no land that makes mana, and every one-land seven, went back.
  Every out-of-mulligans keep (11) had two or more lands. The 22
  two-land keeps at seven are `KeepTwoLandsNeedRamp`'s measured default
  (off). Each could cast a spell by its third land.
- **Land drops:** I scanned every drop in rounds 1–4 by script. None was
  missed with a land in hand. I read each untapped drop made over a
  tapped one on a turn with nothing cast. Each was a bounce land on turn
  1, which would return itself, a held instant (6292105 round 2: the
  Swamp keeps Abrade up beside two checklands), or the one miss below.
  Urban Evolution's extra drop went to Simic Growth Chamber (6292303
  round 4).
- **First plays:** I read every round 2–4 window with two or more casts
  on offer (310) and found no clear miss. The round-4 Staff of
  Compleation plus Rampant Growth set up Avenger of Zendikar next turn
  (6292301). Every pass with castable cards in the postcombat main phase
  held an instant answer.

| window | kind | seed, table, round | issue |
|---|---|---|---|
| `judged-3f327f5a-423-s3` | land | 6292303, T3, round 3 (m3c-tricky-terrain) | #8476 (fixed) |

- **#8476:** with Command Tower, Mountain and Mind Stone out, the seat
  played the second Mountain (+8.30, "unlocks a spell's mana cost") over
  Glacial Fortress (+8.12), cast Devilish Valet and held Pongify, which it
  never cast that turn. In round 4 the Fortress entered tapped, so four
  mana and one white-or-blue source left Zinnia {U}{R}{W}, Boss's
  Chauffeur {4}{W} and Arthur, Marigold Knight in hand. #6765's two-turn
  rule (`land_two_turns.go`) counts 4 + 2 = 6 for the Mountain now and
  3 + 5 = 8 for the Fortress now. But it plays the tapped land only when
  that also casts the commander a turn earlier, and neither order's
  biggest set casts Zinnia. With `Config.LandTwoTurnsSpendsMore`, an
  order that spends at least two more mana value over the two turns,
  still spends mana this turn and casts the commander no later takes the
  tapped land now. A gap of one is left to the old rule, since next
  turn's uncounted draw can fill one mana.

**Measured** (branch `feat/bot-r11-judged92-1`, #8476). Head to head is
two seats with `LandTwoTurnsSpendsMore` on against two with it off
(`heuristic-without:LandTwoTurnsSpendsMore`), both seatings of each deal,
with the round's settings and no decision log.

| measurement | result |
|---|---|
| `judged-3f327f5a-423-s3` | passes: Play Glacial Fortress. With the switch off it plays the Mountain, as on develop |
| `TestTaplandNowSpendsTwoMoreOverTwoTurns` (hand-built: 4 + 2 against 3 + 5, no commander) | the tapped land on, the untapped one off |
| `TestLandChoiceSwitchesFixTheirWindows` | the new switch fixes its window and keeps `judged-1408f749-183-s1`. `LandTwoTurnsMore`'s window `judged-8a4c6df8-560-s1` now passes under either switch, so its row turns both off |
| head to head, T3 (seeds 6292300–315) and T1 (6292100–115) | on 32 / 64, 50.0% (Wilson 38.1–61.9). Won both seatings: on 0, off 0. The same deck won both seatings on all 32 deals, 31 of them on the same turn. The odd one is 6292303, the miss's own deal (10 rounds, then 12). 0 stalls |
| `boteval strength --seeds 4` against the pin `7f9090ce8b6f` | 14 / 24 decided (58.3%, 38.8–75.5), Elo +58, pairs 6 (4/2) / 6 split. Identical to develop `4a4ba2659` game by game |
| strength suite | 2714 / 2912 on develop, 2715 / 2913 with the fix. 0 new misses, pin 894 |

That's noise in games, as expected for a land-order rule that a hand
meets only with a tapland, an untapped land and a colour-hungry next turn
together. The fix removes a clear wrong land drop with no regression.
`go test` passes for `aiseat/...`, `botarena/...`, `cmd/boteval` and
`docsguard`. `go vet` is clean, and golangci-lint reports 0 issues on
`aiseat/heuristic` and `aiseat/suite`. Local Go 1.27.5.

- **Left alone, as my prompt says:** #8228, #7924, #7915, #8348, #8088,
  #7961, #7699, #7912, #8237, #8251, #8178, #8170, #6536, #6537 and
  #7358, and any question-labelled or claimed issue.
