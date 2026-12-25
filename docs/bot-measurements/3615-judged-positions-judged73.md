# Judged positions, judged73 (#3615, S75)

judged72's method on develop `651c07579` (roll-up 83). 24 all-heuristic
four-seat games on 3 new lineups of four precons, each from four different
Commander sets and none used by judged70–72, drawn with
`random.Random(7373000)`. Table *t* (1–3) played 8 games at seeds
7373000 + 100·*t* + *g*, *g* = 0–7 (`--rotate --lockstep --block-grace 0
--decision-log --decision-log-mode all`, turn budget 40, `GOMAXPROCS=1`).
Decks come from the `work/s82-cards` dump, with its 35 `reversible_card`
printings flattened to their front face and its art-series rows dropped.
There were 0 stalls and 0 draws.

| table | decks |
|---|---|
| T1 | mkc-deadly-disguise, dsc-jump-scare, lcc-ahoy-mateys, m3c-tricky-terrain |
| T2 | otc-desert-bloom, mkc-revenant-recon, m3c-eldrazi-incursion, dsc-death-toll |
| T3 | lcc-explorers-of-the-deep, mkc-blame-game, m3c-eldrazi-incursion, blc-squirreled-away |

**The sample.** judged46's weights and quota, drawn with
`random.Random(7373022 + t)`: 48 windows, 16 per table (3 target, 3
activate, 4 cast, 2 block, 2 attack, 1 pass, 1 choice). A window qualifies
with two or more distinct non-mana moves. The weights are ×4 for a seat that
lost, ×3 for rounds 4–10 and ×1.5 for three or more non-mana moves, with at
most one window per game and kind. Mulligans and trigger orders are left
out.

**The judging.** There were three blind passes, one per table. Each sheet
held the board, the seat's hand, graveyards, commander damage, the stack,
the last 30 log lines, the moves without mana taps, and the Oracle text of
every card in view. It did not show the bot's pick. Each disagreement, and
each clear window, was then reviewed against the decision record and the
rest of the turn's log.

- **Result:** 15 clear windows, 29 arguable and 4 trivial. **2 misses:
  4.2% of all windows (Wilson 1.2–14.0). The bot agreed on 13 of 15 clear
  windows (86.7%, 62.1–96.3).**
- **The review moved one blind call.** `T1-01` went from clear to
  trivial. The window held several pending choices at once: Omo's
  everything-counter target, the legend rule and four fight targets. The
  bot answered Omo's own trigger first. The fights were empty anyway: the
  four tokens were copies of the legendary Omo, and the legend rule
  (CR 704.5j) removed them before their triggers resolved. The miss was the
  cast before it (below, #8072).
- **Kept arguable:** `T2-05`. The bot took Incubation Druid's adapt 3
  (+4.35, a permanent +2 mana a turn) over Rishkar's Expertise (draw 4 off
  Captivating Crew, then a free Savvy Trader). It is the one arguable
  window where the bot's pick was outside the judge's set.

| window | kind | seed, table, round | issue |
|---|---|---|---|
| `judged-b9ced725-1199-s3` (`T2-06`) | activate | 7373200, T2, round 6 (dsc-death-toll) | #8114 (fixed on `feat/bot-r11-judged73-1`) |
| `judged-8f655762-1030-s1` (`T1-06`) | activate | 7373103, T1, round 6 (lcc-ahoy-mateys) | #8115 (fixed on `feat/bot-r11-judged73-2`) |

- **#8114:** Yuma, Proud Protector (6/6) was blocked by Whisperwood
  Elemental, Eternal Witness and two face-down 2/2s. Yuma died either way.
  The bot sacrificed Whisperwood at +0.20 "dying anyway". That freed
  Yuma's 6 damage for Witness and both 2/2s. `losingCombat` read the
  blocker as lost because it was among the attacker's kills. It did not
  ask what the attacker kills of the other blockers once it is gone.
  Fixed by `Config.BlockerShieldsOthers` (`blocker_frees_damage.go`).
- **#8115:** after combat, with every land tapped, the bot moved its
  tapped Treasure onto a tapped Admiral Brass. The {1} was paid by
  sacrificing its untapped Treasure, which Gemcutter Buccaneer also makes
  an Equipment. #7938's guard counts only an attached Treasure as costly.
  Fixed by `Config.EquipKeepsTreasureEquipment`
  (`equip_payment_attached.go`).

**Off the sample.**
- **#8072 (evidence, claimed by bot96):** seed 7373106, round 10, seat 1.
  Aggressive Biomancy for X=4 on the commander Omo tied with a Spirit
  token at +5.20, and Omo was copied. Its "tokens that are copies of" is
  the plural wording #8072 names.
- **Scan of every card offered 10 or more times and never used.** No
  clear miss:
  - Hour of Promise (23 offers in 2 games, +0.80) and Deadbridge Chant
    (14, +3.00) lost to bigger casts on the same turns.
  - Cold-Eyed Selkie (21, +0.69 to +2.14), Chasm Skulker (43, +1.23) and
    Marrow-Gnawer (13, +2.63) lost to better creatures.
  - Swarmyard Massacre (13) was priced below the pass as a wipe (−3.0 to
    −6.0). From round 7 on, its seat had the most creatures.
  - Selfless Squire, Temple Bell and the combat pumps (Boros Reckoner,
    Ainok Strike Leader, Skola Grovedancer) were held, as in earlier rounds.

**In the suite.** judged73 adds 4 `judged` positions on
`feat/bot-r11-judged73-1`. One is the #8114 miss, which passes with the fix.
The other three are agreements:
- `judged-e0190002-1997-s3` (T3-06): Karn's +1 on Everflowing Chalice
  ({0}), which dies as a 0/0.
- `judged-116e3272-1564-s3` (T1-11): Glitch Interpreter joins the block
  that kills Omo.
- `judged-27fb14e0-1367-s0` (T2-12): no second blocker beside Lazav.

`feat/bot-r11-judged73-2` adds a fifth, the #8115 miss.

**Not done this round:** a third fix. #8072's cast is claimed, and no
other class met the bar. The pin's agreement on the clear windows wasn't
measured.
