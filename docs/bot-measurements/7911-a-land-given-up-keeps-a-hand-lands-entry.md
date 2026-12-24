# A land given up keeps a hand land's entry (#7911, judged61)

judged61 (#3615, round 11 A) played 24 all-heuristic four-seat precon games on
develop `5bcac2861`. There were three new lineups, each of four precons from
four different Commander sets, drawn from the decks the measurement docs name
least. Table *t* (1–3) played 8 games at seeds 6161000 + 100·*t* + *g*, *g* = 0–7
(`--rotate --lockstep --block-grace 0 --decision-log --decision-log-mode all`,
turn budget 40, `GOMAXPROCS=1`). Decks come from the `work/s82-cards` dump,
with its 35 `reversible_card` printings flattened to their front face. There
were 0 stalls and 0 draws.

| table | decks |
|---|---|
| T1 | dsc-endless-punishment, lcc-explorers-of-the-deep, otc-grand-larceny, m3c-eldrazi-incursion |
| T2 | otc-desert-bloom, blc-squirreled-away, lcc-veloci-ramp-tor, mkc-deep-clue-sea |
| T3 | mkc-blame-game, dsc-miracle-worker, lcc-ahoy-mateys, blc-animated-army |

**The sample.** judged46's rules (two or more distinct non-mana moves;
weights ×4 for a seat that lost, ×3 for rounds 4–10, ×1.5 for three or more
moves; at most one window per game and kind). There were two draws:

- The first, `random.Random(6161022 + t)`, took per table 3 cast, 2 activate,
  2 choice, 2 block, 2 attack, 1 pass and 1 land: 39 windows.
- The second, `random.Random(6161122 + t)`, took 4 cast, 3 activate, 3 choice,
  1 block and 1 attack, less the windows already drawn: 35.

That is 74 windows in all. Six blind passes judged them, one per table and
draw, each from a sheet holding the board, the hand, graveyards, commander
damage, the last 30 log lines, the moves and the oracle text of every card in
view.

**The review.** Each clear window where the judge's answer left out the bot's
move was checked against the rest of the turn. There were 7. One was kept and
6 moved to arguable:

- Ongoing Investigation over Talisman of Unity, the only white source, with
  Morska waiting (filed as #7910, closed). Traced through `decideRockNow`, Sol
  Ring pays for the Talisman next turn, so both orders cast Morska on the same
  turn (+6.38 against +7.65).
- An animated Mountain blocked Hazel of the Rootbloom over Tireless Tracker.
  Angrath's Marauders doubles the block's damage, so it kills Hazel, the
  commander.
- Deeproot Elite attacked at 6 life. The block it drew killed Gonti, and the
  creatures at home covered the crack-back.
- Currency Converter's free {T} made a 2/2 Rogue from its exiled Hedron Archive
  in upkeep.
- Ant Queen's token before a Blood dig. Both still fit the mana, so only the
  order differs.
- Walking Ballista killed a 1/1 flying Faerie Rogue at 3 life.

| draw | windows | clear | arguable | trivial | heuristic agrees on the clear ones | misses |
|---|---:|---:|---:|---:|---|---:|
| first | 39 | 25 | 12 | 2 | 25 of 25 | 0 |
| second | 35 | 7 | 26 | 2 | 6 of 7 | 1 |
| **all** | **74** | **32** | **38** | **4** | **31 of 32 (96.9%, 84.3–99.4)** | **1 (1.4% of all, 0.2–7.3)** |

The one miss is `judged-22173c63-1664-s3`, fixed below. The 91 "unrecognised
choice" windows in the logs (discover, cascade, Sunbird's Invocation, mutate)
were read too. They held no clear miss: the one discover declined was Wrath
of God against the bot's own board of five creatures.

## The fix (#7911)

Yuma, Proud Protector's "sacrifice a land to draw a card" took the Forest
(`judged-22173c63-1664-s3`: deal 6161203, seat 3, turn 10). The bot controlled
Sunpetal Grove, Spectator Seating, Command Tower, a Forest and a Mountain, and
held Canopy Vista. The Vista was played next and entered tapped, because one
basic was left. On that turn the mana it lost bought nothing, but the rule
holds on any turn.

`Config.LandGiveUpKeepsEntry` (`land_give_up_entry.go`) adds
`landGiveUpEntryPrice` (0.45) to `landGiveUpColors` for each land in hand
that `landEntry` reads as untapped now and tapped without the land given up.
It needs `LandGiveUpColors`.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head, two seats with the switch against two without (`heuristic-without:LandGiveUpKeepsEntry`), both seatings, rotation, lockstep, `--block-grace 0`, turn budget 40, `GOMAXPROCS=1`, on T2 (Yuma's table) | 7911000–7911015 | 32 | 16 / 32, 50.0% (33.6–66.4) |
| the same on T1 | 7911100–7911115 | 32 | 16 / 32, 50.0% (33.6–66.4) |
| both | | 64 | **32 / 64, 50.0% (38.1–61.9), Elo +0**. Every deal was won by the same chair in both seatings, on the same turn: an exact mirror |
| `boteval strength --tables precon --seeds 4 --seed 7912000` against the pin, develop `5bcac2861` | 7912000–7912003 | 48 | 31 / 48, 64.6% (50.4–76.6), Elo +104; pairs 9 same (current 8, baseline 1) / 15 split |
| the same deals on this branch | 7912000–7912003 | 48 | 31 / 48, the same 48 games move for move (each winner on the same turn) |

Suite (2760 positions with judged61's 9): develop 2408, this branch 2409, pin 828. Only `judged-22173c63-1664-s3` changes.

The games can't tell the fix from noise, because the give-up never met a
conditional land in hand in them. The fix is kept because it removes a
clearly wrong decision, with no regression in the games or the suite.

**In the suite.** judged61 adds 9 `judged` positions, each tagged by kind and
`miss` or `agree`:

- the miss `judged-22173c63-1664-s3`, which now passes;
- one agreement per kind: `judged-2ce1fdbc-1071-s3` (cast),
  `judged-3498c27d-1962-s2` and `judged-eb1845f3-1265-s3` (activate),
  `judged-2ce1fdbc-893-s0` (block), `judged-504c4d4a-1352-s2` (attack),
  `judged-22173c63-595-s3` (choice), `judged-96647712-295-s2` (land) and
  `judged-a1a3d490-1462-s3` (pass).
