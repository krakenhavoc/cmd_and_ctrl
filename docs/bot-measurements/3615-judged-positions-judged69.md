# Judged positions, judged69 (#3615, S75)

judged66's method on develop `bbb24f82a` (roll-up 76). 24 all-heuristic
four-seat games on 3 new lineups of four precons, each from four different
Commander sets. Table *t* (1–3) played 8 games at seeds 6969000 + 100·*t* +
*g*, *g* = 0–7 (`--rotate --lockstep --block-grace 0 --decision-log
--decision-log-mode all`, turn budget 40, `GOMAXPROCS=1`). Decks come from
the `work/s82-cards` dump, with its 35 `reversible_card` printings
flattened to their front face and its art-series rows dropped. There were
0 stalls and 0 draws.

| table | decks |
|---|---|
| T1 | dsc-jump-scare, lcc-ahoy-mateys, mkc-deep-clue-sea, blc-family-matters |
| T2 | otc-most-wanted, m3c-creative-energy, blc-animated-army, dsc-death-toll |
| T3 | mkc-revenant-recon, lcc-blood-rites, otc-desert-bloom, m3c-tricky-terrain |

**The sample.** judged46's weights and quota, drawn with
`random.Random(6969022 + t)`: 48 windows, 16 per table (3 target, 3
activate, 4 cast, 2 block, 2 attack, 1 pass, 1 choice). A window qualifies
with two or more distinct non-mana moves. The weights are ×4 for a seat
that lost, ×3 for rounds 4–10 and ×1.5 for three or more non-mana moves,
with at most one window per game and kind. Mulligans and trigger orders are
left out.

**The judging.** There were three blind passes, one per table. A sheet held
the board, the seat's hand, graveyards, commander damage, the stack, the
last 30 log lines, the moves without mana taps, and the Oracle text of
every card in view. It did not show the bot's pick. Each disagreement was
then reviewed against the rest of the turn's log.

- **Result:** 25 clear windows and 23 arguable. **2 misses: 4.2% of all
  windows (Wilson 1.2–14.0). The bot agreed on 23 of 25 clear windows
  (92.0%, 75.0–97.8).**
- **The review** changed five blind clear calls:
  - Two were judge errors:
    - `T1-16`: the first of two Lamentation encore triggers had already
      targeted Morska. The sheet showed only the second one.
    - `T3-06`: Chalice of the Void on 1 counters Currency Converter, which
      costs {1} in this dump. The judge read it as {2}.
  - Three became arguable:
    - `T1-11`: Admiral Brass chumped Morska (9/8) at 28 life. Morska had
      already dealt 7 commander damage, and 9 more would leave it one hit
      from 21.
    - `T2-01`: a pointless Domri fight before a Kalonian Hydra swing that
      kills the last opponent whatever else is done.
    - `T3-02`: the judge took the bot's turn to be next. Two opponents act
      first, so holding Path to Exile with the two Plains is defensible.

| window | kind | seed, table, round | issue |
|---|---|---|---|
| `judged-f819b04f-786-s3` (`T1-07`) | cast | 6969107, T1, round 5 (dsc-jump-scare) | #8056 (known miss) |
| `judged-eba0d739-1995-s3` (`T3-08`) | cast | 6969300, T3, round 10 (m3c-tricky-terrain) | #8057 (known miss) |

- **#8056:** no land in hand, four lands and Zimone out. The bot cast
  Kheru Spellsnatcher (+3.25) over Mulch (+0.10), which finds the turn's
  land about 9 times in 10. A trial declaration
  (`reveals_lands_to_hand`) priced the drop at its chance and counted the
  land's mana in the turn plan above a 0.8 chance. Mulch only reached
  +0.36, and the plan Mulch → Glitch Interpreter (0.36 + 2.89) tied Kheru,
  because the drop itself is worth about 0.30 here (Zimone's manifest
  included). The trial was dropped; what is left is on the issue.
- **#8057:** Wonderscape Sage discarding Brawn gives the team trample.
  About 45 power into three blockers that soak 12 would kill the
  opponent at 24. The bot cast Brawn as a summoning-sick 3/3 instead.
  Seeing this needs a plan across the outlet, the discard and combat
  (`tier:3-design`).

**Off the sample.** The scan was every card offered 10 or more times and
never used. Spine of Ish Sah is #8050 and Skysovereign is #8051. The rest
had a reason on the board, or were arguable:
- Mission Briefing (71 offers) was held as a removal answer with
  Akroma's Vengeance and Unexplained Absence in the graveyard.
- Helm of the Host lost to better casts in every offer.
- Whisperwood Elemental's sacrifice is for a wipe.
- Temple Bell is symmetric.

#7242's two Anger windows (`judged-42c4382e-1797-s0`,
`judged-7edd50c5-1208-s2`) can't pass from Anger's `graveyard_team_with`
declaration: their frozen views predate it. No incarnation discard came
up in these 24 games.

**In the suite.** judged69 adds 5 `judged` positions on
`feat/bot-r11-judged69-1`: the two misses above, as known misses, and
three agreements:
- `judged-61aaceec-1443-s1` (T2-11): no block against Winter at 36 life.
- `judged-c55822d5-1899-s1` (T3-14): Tower Winder stays home against three
  fliers at 16 life.
- `judged-f819b04f-644-s0` (T1-13): Kopala kills Ugin on 1 loyalty.

**Not done this round:** no fix. #8056's trial did not reach its window,
and #8057 is a design issue. The pin's agreement on the clear windows
wasn't measured.
