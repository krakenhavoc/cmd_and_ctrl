# Judged positions, judged71 (#3615, S75)

judged69's method on develop `99ec60b66` (roll-up 80). 24 all-heuristic
four-seat games on 3 new lineups of four precons, each from four different
Commander sets, drawn with `random.Random(7171000)`. Table *t* (1–3) played 8
games at seeds 7171000 + 100·*t* + *g*, *g* = 0–7 (`--rotate --lockstep
--block-grace 0 --decision-log --decision-log-mode all`, turn budget 40,
`GOMAXPROCS=1`). Decks come from the `work/s82-cards` dump, with its 35
`reversible_card` printings flattened to their front face and its art-series
rows dropped. There were 0 stalls and 0 draws.

| table | decks |
|---|---|
| T1 | otc-most-wanted, dsc-miracle-worker, blc-peace-offering, m3c-eldrazi-incursion |
| T2 | blc-squirreled-away, m3c-tricky-terrain, dsc-endless-punishment, otc-grand-larceny |
| T3 | dsc-jump-scare, otc-quick-draw, mkc-blame-game, lcc-blood-rites |

**The sample.** judged46's weights and quota, drawn with
`random.Random(7171022 + t)`: 48 windows, 16 per table (3 target, 3
activate, 4 cast, 2 block, 2 attack, 1 pass, 1 choice). A window qualifies
with two or more distinct non-mana moves. The weights are ×4 for a seat that
lost, ×3 for rounds 4–10 (the record's `turn`, which is the round) and ×1.5
for three or more non-mana moves, with at most one window per game and kind.
Mulligans and trigger orders are left out.

**The judging.** There were three blind passes, one per table. A sheet held
the board, the seat's hand, graveyards, commander damage, the stack, the last
30 log lines, the moves without mana taps, and the Oracle text of every card
in view. It did not show the bot's pick. Each disagreement was then reviewed
against the rest of the turn's log.

- **Result:** 20 clear windows and 28 arguable. **1 miss: 2.1% of all
  windows (Wilson 0.4–10.9). The bot agreed on 19 of 20 clear windows
  (95.0%, 76.4–99.1).**
- **The review** changed two blind calls:
  - `T2-04` went from arguable to a clear miss. The blind pass rejected
    the bot's move but called the window arguable. Every return of
    Wonderscape Sage's cost ties at +0.60, and the token it returned
    ceases to exist (CR 111.7). That is a rule, not a judgment.
  - `T3-12` became an agreement. Against Titania (double strike) and a
    15/15 trampling Worldspine Wurm at 9 life, the bot put the face-down
    Island and its Ape on Titania where the judge wanted two face-down
    cards. It then stacked six blockers on the Wurm and lived at 9.
- **Kept arguable:** `T3-04`, Nevinyrral's Disk (+7.24) with Dragon Tempest
  and Stella beside it. The opponents lose Thundermaw Hellkite, Yedora and
  three Demons, but each Demon carries Clavileño's granted "draw and a
  4/3" dies trigger.

| window | kind | seed, table, round | issue |
|---|---|---|---|
| `judged-04f858b8-954-s1` (`T2-04`) | activate | 7171204, T2, round 6 (m3c-tricky-terrain) | #8069 (fixed on `feat/bot-r11-judged71-1`) |

- **#8069:** an activated ability's return-a-permanent cost was free
  (`activateParams.ReturnIDs`; only ninjutsu priced its return). So
  Wonderscape Sage's seven "(returning X)" variants tied, and the first one,
  the Forest Dryad token, was taken. A cast's return cost already charged
  `selfReturnCost`. Fixed by `Config.ActivationReturnsTokenCost`
  ([8069-a-returned-token-pays-an-activation.md](8069-a-returned-token-pays-an-activation.md)).

**Off the sample.** The scan covered every card offered 10 or more times
and never used.
- **Demonic Covenant: #8070**, 41 offers in 5 seat-games, cast once.
  That is 22 offers in 2 games for `dsc-endless-punishment` and 19 in 3 for
  `dsc-miracle-worker`. Its end-step 5/5 flier declares nothing, and a
  `your_end_step` firing row was never priced. Fixed on
  `feat/bot-r11-judged71-2`.
- **Arguable, kept:**
  - Ghostly Prison and Propaganda (40 offers in 3 games) were priced
    +0.80 to +1.85. They lost to casts that were as good on those boards,
    and the 8-life seat that held them won.
  - Phyrexian Arena (11) lost to Soaring Lightbringer and Hall of
    Heliod's Generosity loops.
  - Riot Control (403, in one game) is a held fog.
- **The rest had a reason on the board:** the Commander's Sphere and Mind
  Stone sacrifices, Rolling Hamsphere, Temple Bell, Wayfarer's Bauble held
  for a later land, and Immortal Obligation (#7939 holds it heads-up).

**In the suite.** judged71 adds 4 `judged` positions on
`feat/bot-r11-judged71-1`: the #8069 miss, which passes with the fix, and
three agreements:
- `judged-de40d82b-395-s1` (T1-06): Ugin's −3 at Kalonian Hydra before it
  swings.
- `judged-553ebb6d-842-s2` (T2-12): Jyoti and the Forest Dryad join
  Vinewall's block to kill Gonti while its controller is tapped out.
- `judged-bba0821e-1539-s3` (T3-11): no third blocker on Rashmi, which two
  4/4s already kill.

`feat/bot-r11-judged71-2` adds a fifth, `judged-de40d82b-1776-s3`, the
Covenant window. Its frozen view carries the end-step row's declaration.

**Not done this round:** a third fix. No other class met the bar. The pin's
agreement on the clear windows wasn't measured.
