# Karn's +1 spares the bot's own mana value 0 artifact (#7583), and judged50

## The round: judged50 (#3615, S75)

judged48's method on develop `a5a6f1cf6` (roll-up 56), precon decks only:
48 all-heuristic four-seat games on 6 new lineups of four precons, each
from a different Commander set. The lineups were drawn with Python's
`random.Random(7720000)`, weighted toward the decks judged44, judged46 and
judged48 played least, and checked against their lineups and the six
`--tables precon` lineups. Table *t* (1–6) played 8 games at seeds
7720000 + 100·*t* + *g*, *g* = 0–7 (`--rotate --lockstep --block-grace 0
--decision-log --decision-log-mode all`, turn budget 60, `GOMAXPROCS=1`
per table, #7387). Decks come from the `work/s82-cards` dump, with its 35
`reversible_card` printings flattened to their front face and its
art-series rows dropped. 0 stalls, 0 draws. Most games reached the
decision log's 256 MiB cap late in the game, so the sample holds no
window after a game's cap.

| table | decks |
|---|---|
| T1 | dsc-death-toll, mkc-revenant-recon, m3c-graveyard-overdrive, blc-animated-army |
| T2 | m3c-tricky-terrain, dsc-miracle-worker, mkc-deep-clue-sea, blc-squirreled-away |
| T3 | mkc-blame-game, blc-family-matters, dsc-jump-scare, m3c-tricky-terrain |
| T4 | dsc-death-toll, m3c-creative-energy, mkc-deadly-disguise, blc-peace-offering |
| T5 | m3c-eldrazi-incursion, lcc-ahoy-mateys, blc-squirreled-away, dsc-endless-punishment |
| T6 | dsc-death-toll, otc-quick-draw, lcc-veloci-ramp-tor, mkc-blame-game |

**The sample** is judged46's: two or more distinct non-mana moves, no two
sharing a label; ×4 for a seat that lost, ×3 for rounds 4–10, ×1.5 for
three or more non-mana moves; at most one window per game and kind;
mulligans, trigger orders and replacement orders left out. Each table has
judged46's quota (4 target, 3 activate, 3 cast, 2 block, 2 attack, 1
pass/hold, 1 choice, and on odd tables 1 land), drawn with
`random.Random(7720022 + t)`: 99 windows. `suite run` reproduced the
in-game pick on all 99.

**The judging.** Six blind passes judged the sheets, one table each. A
sheet held the board, the hand, graveyards, commander damage, the stack
and any pending choice, the last 30 log lines, the moves without mana
taps (a target move annotated with its card's controller), and the oracle
text of every card in view. The passes found 15 clear misses. A second
review re-derived each against the log of the rest of that turn and the
next. It kept 11. It moved two to arguable (Retreat to Coralhelm before
the land drop, one minor trigger; Mirko chumping Brawn at 10 against a
7/7 coming) and found two judge errors. Lifelink gains from a blocked
creature's damage too, so blocking the Fanatic stops no life gain. And
the bot did equip Skullclamp, cast Sol Ring and crack Wayfarer's Bauble
in the same main phase.

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees |
|---|---:|---|---:|---:|
| attack | 12 (5, 0) | 6 of 7 (86%, 49–97) | 1 | 4 |
| block | 12 (4, 1) | 6 of 7 (86%, 49–97) | 1 | 5 |
| target | 24 (5, 8) | 9 of 11 (82%, 52–95) | 2 | 5 |
| cast | 18 (10, 0) | 6 of 8 (75%, 41–93) | 2 | 5 |
| activate | 18 (6, 3) | 5 of 9 (56%, 27–81) | 4 | 4 |
| choice | 6 (2, 0) | 3 of 4 (75%, 30–95) | 1 | 2 |
| pass / hold | 6 (2, 0) | 4 of 4 (100%, 51–100) | 0 | 4 |
| land | 3 (1, 0) | 2 of 2 (100%, 34–100) | 0 | 2 |
| **all** | **99 (35, 12)** | **41 of 52 (79%, 66–88)** | **11 (11.1%, 6–19)** | **31** |

The miss rate over all 99 windows is 11.1% (6–19), against judged48's
2.0% (1–7) and judged46's 3.0% (1–8) on the same kind of table. Over the
52 clear windows it is 21.2% (12–34). This round's passes called more
windows clear (52 of 99, against judged48's 40). The pin misses 21 of
the 52, 10 of the 11 misses among them, so today's lead over the pin is
10 windows. Activations carry the most misses: 4 of 9 clear.

| window | kind | seed, table, round (deck) | issue |
|---|---|---|---|
| `judged-79629853-1774-s2` | activate | 7720107, T1, round 10 (blc-animated-army) | #7587 |
| `judged-79629853-941-s0` | choice | 7720107, T1, round 6 (mkc-revenant-recon) | #7331 |
| `judged-e713e487-1319-s2` | target | 7720202, T2, round 7 (m3c-tricky-terrain) | #6699 |
| `judged-0e07623d-1494-s3` | activate | 7720300, T3, round 7 (m3c-tricky-terrain) | #7535 |
| `judged-3ded498a-440-s2` | cast | 7720304, T3, round 3 (dsc-jump-scare) | #7585 |
| `judged-5c65e057-663-s1` | attack | 7720306, T3, round 4 (m3c-tricky-terrain) | #7586 |
| `judged-d21cdc1a-1190-s3` | activate | 7720302, T3, round 7 (blc-family-matters) | #7583 (fixed below) |
| `judged-67550432-1270-s1` | activate | 7720405, T4, round 7 (dsc-death-toll) | #7584 (fixed on judged50-2) |
| `judged-26a109ca-808-s0` | target | 7720503, T5, round 5 (lcc-ahoy-mateys) | #7588 |
| `judged-a0655c2f-1574-s0` | cast | 7720507, T5, round 8 (lcc-ahoy-mateys) | #6610 |
| `judged-e623cdb3-1421-s2` | block | 7720500, T5, round 9 (blc-squirreled-away) | #6791 |

- #7583 is new: Karn, the Great Creator's +1 went at the bot's own
  Treasure, which died as a 0/0.
- #7584 is new: Ishkanah's {6}{B} drain for 1 life with the bot's own
  Temple scry on the stack.
- #7585 is new: Ainok Survivalist was cast face up with the mana for its
  megamorph cast open.
- #7586 is new: Omo stayed home from a safe attack whose trigger turns
  Urza's Tower into all three Urza lands.
- #7587 is new: Steelbane Hydra paid {2}{G} and a counter for a destroy
  that the bot's own Wickerbough Elder, on the stack, does for {G}.
- #7588 is new: Hazel's Brewmaster exiled the bot's own Kopala over
  Walking Ballista.
- The other five are evidence on open issues. #7331: a surveil kept
  Reassembling Skeleton on top. #7535: Walking Ballista fired every
  counter at a player to fizzle Redemption Arc's goad on itself. #6610: a
  Blood Pact kill through Spiteful Visions was missed. #6699: Eternal
  Witness returned Bane of Progress. #6791: no chump against a 24-damage
  swing at 34.

**In the suite.** judged50 adds 30 `judged` positions, each tagged by
kind with a third tag of `miss`, `pin-miss` or `agree`: the 11 misses,
with the bot's move as a reject and a `known-misses/` file for each
unfixed one; the 11 clear windows that only the pin misses; and one
agreement per kind (8). On develop `a5a6f1cf6` with the positions, today's
heuristic passes 2111 of 2579 and the pin 776; on develop `cb951e9f5`, which
this branch is rebased on, 2120 of 2584 and the pin 779.

## The fix: Config.ManaValueAnimateSparesOwn (`mv_animate_own.go`)

judged32's `PriceManaValueAnimate` (#7328) prices an opponent's pick of
"target noncreature artifact becomes an artifact creature with power and
toughness each equal to its mana value" by what the change does. A pick
of the bot's own artifact kept the ordinary price, a bonus over no pick.
In `judged-d21cdc1a-1190-s3` the +1 went at the bot's own Treasure (+1.30)
over the +1 with no target (+0.90). The Treasure has mana value 0, so it
died as a 0/0 (CR 704.5f). It was also the mana that, with three open
lands, paid for Alchemist's Talent's level 3. With the switch, an own
pick of mana value 0 is priced as the permanent lost,
`manaValueAnimateOwnLoss` (0.5), below no pick. An own artifact of mana
value 1 or more keeps the ordinary price.
`TestKarnPlusOneSparesTheBotsOwnTreasure` fails with the switch off;
`TestKarnPlusOneStillKillsAnOpponentsZeroBesideTheBotsTreasure` is the
guard.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-without:ManaValueAnimateSparesOwn`, two seats each, both seatings, rotated, lockstep, `--block-grace 0`, `GOMAXPROCS=1` per process (#7387), on judged50's T3 (the Karn table: mkc-blame-game, blc-family-matters, dsc-jump-scare, m3c-tricky-terrain) and the blc precon table (blc-animated-army, blc-family-matters, blc-peace-offering, blc-squirreled-away) | 7721000–7721015, 7721100–7721115 | 64 | 32 / 64, 50.0% (38.1–61.9), Elo +0; pairs 0 / 0 / 32 split, an exact mirror; 0 stalls |
| `boteval strength --tables precon --seeds 4` against the pin, one process per table at `GOMAXPROCS=1`, develop then this branch | 7724000–7724003 | 48 | identical, game for game: 31 / 48, 64.6% (50.4–76.6), Elo +104; pairs 10 / 3 / 11 split |
| strength suite, develop plus judged50's positions, then this branch | | 2579 / 2584 | on `a5a6f1cf6` 2111 → 2112 (pin 776), on `cb951e9f5` 2120 → 2121 (pin 779); only `judged-d21cdc1a-1190-s3` changes, and its known-misses file goes |

The games were played on `a5a6f1cf6`, before the rebase. They cannot tell
the fix from noise: the window is rare, and the
head to head played the same 64 games with and without it. It is kept
because it removes a clearly wrong decision, with no regression in the
games or the suite.
