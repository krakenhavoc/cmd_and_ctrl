# Judged positions, judged70 (#3615, S75)

judged69's method on develop `99ec60b66` (roll-up 80), with a smaller
quota. 24 all-heuristic four-seat games on 3 new lineups of four precons,
each from four different Commander sets, picked from the decks the
judged rounds have played least (otc-quick-draw, mkc-deadly-disguise,
m3c-graveyard-overdrive). Table *t* (1–3) played 8 games at seeds
7070000 + 100·*t* + *g*, *g* = 0–7 (`--rotate --lockstep --block-grace 0
--decision-log --decision-log-mode all`, turn budget 40, `GOMAXPROCS=1`).
Decks come from the `work/s82-cards` dump, with its 35 `reversible_card`
printings flattened to their front face and its art-series rows dropped.
There were 0 stalls and 0 draws.

| table | decks |
|---|---|
| T1 | otc-quick-draw, mkc-deadly-disguise, m3c-graveyard-overdrive, blc-animated-army |
| T2 | mkc-revenant-recon, dsc-death-toll, lcc-blood-rites, otc-most-wanted |
| T3 | blc-family-matters, mkc-deep-clue-sea, lcc-veloci-ramp-tor, otc-desert-bloom |

**The sample.** judged46's weights, with a quota of 12 a table (2 target,
2 activate, 3 cast, 2 block, 1 attack, 1 pass, 1 choice), drawn with
`random.Random(7070022 + t)`: 36 windows. A window qualifies with two or
more distinct non-mana moves. The weights are ×4 for a seat that lost,
×3 for rounds 4–10 and ×1.5 for three or more non-mana moves, with at
most one window per game and kind. Mulligans are left out. One trigger
order was drawn as a choice and set aside as trivial.

**The judging.** One blind pass judged all 36 sheets. A sheet held the
board, the seat's hand, graveyards, the stack, the pending choice, the
last 30 log lines and the moves without mana taps (`boteval suite render`
with its markers stripped), plus the Oracle text of any card in doubt.
It did not show the bot's pick. Each disagreement was then checked
against the rest of the turn's log.

- **Result:** 10 clear windows, 23 arguable and 3 trivial. **1 miss: 2.8%
  of all windows (Wilson 0.5–14.2). The bot agreed on 9 of 10 clear
  windows (90.0%, 59.6–98.2).**
- **The review** changed one blind clear call. `T1-03`: Conduit of Worlds
  was activated (+6.98) after the seat had cast Conduit itself that turn,
  so its "if you haven't cast a spell this turn" cast could not happen.
  The bot then cast Thought Vessel, the judged move, so the activation
  cost nothing and the window is counted as arguable.
- **Trivial:** `T1-09` (1 life against four tramplers with 24 power and 20
  toughness to block them), `T2-03` (Panoptic Projektor with no face-down
  spell to cast) and `T2-12` (a trigger order).

| window | kind | seed, table, round | issue |
|---|---|---|---|
| `judged-cbb8aa5a-1626-s1` (`T1-12`) | choice | 7070104, T1, round 10 (mkc-deadly-disguise) | #8073 (fixed on `feat/bot-r11-judged70-1`) |

- **#8073:** Tesak's 5 damage was divided between Squirrel Sovereign
  ("Other Squirrels you control get +1/+1") and a 4/4 Squirrel Mob. The
  bot put 4 on Mob. 2 on Sovereign and 3 on Mob kills both, because Mob is
  a 2/2 once Sovereign is gone. #6901's `DamageByKills` prices a lord's
  bonus but not the blocker that the bonus kept alive.
  `Config.DamageLordShrink` counts it.

**Off the sample.** The scan was every card offered 10 or more times and
never used. The long tails are symmetric or situational: Temple Bell
(959 offers), Whisperwood Elemental's sacrifice, Tangletrove Kelp,
Rolling Hamsphere's crew, Riot Control and Courageous Resolve. Blade
Splicer (15) and Hanged Executioner (26) lost to better casts in every
offer: a Karn-enabled free cast and Spine of Ish Sah. Rishkar's Expertise
is #7974. Of the 35 combat damage divisions the bot made, 2 had a lord
among the blockers, and only #8073's window changes.

**In the suite.** judged70 adds 4 `judged` positions on
`feat/bot-r11-judged70-1`. One is the miss above, which passes with
#8073's switch. Three are agreements:
- `judged-122e2090-1507-s3` (T3-07): at 8 life, facing 38 power with one
  blocker, flash in Final-Word Phantom as a second blocker.
- `judged-c599ddb0-1516-s0` (T3-12): Junk Winder's 5 kills Tributary
  Instructor over Deeproot Elite plus 3 to the Instructor.
- `judged-4e83f29b-1377-s0` (T1-02): Diluvian Primordial casts heuristic2's
  Terminate, not Sylvan Scrying.

**Not done this round:** a second and third fix. The sample had one clear
miss. The pin's agreement on the clear windows wasn't measured.
