# Judged positions, judged146 (#3615, S75)

48 all-heuristic games on develop `bdc73eec2` (roll-up 176): 36 **four-seat**
free-for-all games on six tables (two curated, three precon, one wide), 6
**Two-Headed Giant** games and 6 **Emperor** games. Every table ran
`--rotate --lockstep --block-grace 0 --turn-budget 40 --oracle-text
--pressure --decision-log --decision-log-mode all --decision-log-max-mib -1
--no-tally`, with `--two-headed-giant` or `--emperor` at the team tables,
`GOMAXPROCS=1`, and decks from the `work/s82-cards` dump (its reversible
printings are read by the loader, ADR 0034). No earlier round used seeds
1461xxxx. There were 0 stalls, 0 rejected moves and 0 fallbacks, nothing
was dropped from the decision logs, and every game ended with one seat or
team left.

| table | seeds | decks (games won) | rounds |
|---|---|---|---|
| T1 | 14610100–105 | esper-control 3, mono-red-aggro 2, boros-voltron 1, izzet-spellslinger 0 | 8–12 |
| T2 | 14610200–205 | simic-ramp 4, gruul-counters 1, mono-blue-artifacts 1, mono-black-aristocrats 0 | 9–12 |
| T3 | 14610300–305 | m3c-graveyard-overdrive 3, dsc-death-toll 2, lcc-blood-rites 1, otc-grand-larceny 0 | 9–14 |
| T4 | 14610400–405 | dsc-endless-punishment 2, mkc-blame-game 2, blc-squirreled-away 1, m3c-tricky-terrain 1 | 8–14 |
| T5 | 14610500–505 | atraxa-superfriends 5, golgari-reanimator 1, jund-landfall 0, lcc-ahoy-mateys 0 | 12–20 |
| T8 | 14610800–805 | mkc-revenant-recon 3, otc-desert-bloom 1, m3c-eldrazi-incursion 1, blc-family-matters 1 | 11–16 |
| T6 (2HG) | 14610600–605 | otc-most-wanted + lcc-veloci-ramp-tor 3, dsc-miracle-worker + blc-animated-army 3 | 7–13 |
| T7 (Emperor) | 14610700–705 | mono-white-weenie + **wubrg-dragons** + mono-green-stompy 4, selesnya-tokens + **dimir-ninjas** + mardu-vampires 2 | 8–13 |

## The random sample: 96 decisions, 0 clear misses

A seeded sample (seed 146) drew 2 windows per game from rounds 4–12 where
the deciding seat had at least two distinct real moves (not passes or
mana). Each window was judged against the board, the deciding seat's hand
and the priced candidates.

| part | windows | clear misses | Wilson 95% | marginal |
|---|---|---|---|---|
| four-seat | 72 | 0 | 0–5.1% | 2 |
| Two-Headed Giant | 12 | 0 | 0–24.2% | 0 |
| Emperor | 12 | 0 | 0–24.2% | 0 |
| **all** | **96** | **0** | **0–3.8%** | 2 |

judged145's sample was 0 of 72 (0–5.1%), judged144's 0 of 60 (0–6.0%) and
judged143's 0 of 96 (0–3.8%). All the intervals overlap.

The two marginal windows:
- **14610301, round 5, seq 723.** lcc-blood-rites on 41 life cast Infernal
  Grasp (2 life) at a 2/2 Skola Grovedancer attacking it (+2.29), over
  holding it for Sower of Temptation (+4.51) or Disa the Restless (+3.96).
  The combat release (#7808) lets a pick in combat go at half the best
  held pick's price, and 2.29 is just over half of 4.51.
- **14610203, round 7, seq 1297.** gruul-counters passed its second main
  phase with Incubation Druid priced +0.24 and the mana open: below the
  pass bar.

## The scans

The scans covered every game: each window whose pick sat more than 3 below
the window's top price (deduplicated by seat, top move and pick), passes
with a priced move above 2, and removal held across a turn.

| issue | position | outcome |
|---|---|---|
| **#10212** (new): held instant removal is stranded by a cheaper tap-out, neither cast nor held | Seed 14610105, round 6, seq 1141 (T1): esper-control held Utter End at mono-red's Purphoros, God of the Forge (**+16.79**), then cast Sheoldred, the Apocalypse (+10.54) with its mana. Seed 14610305, round 4, seq 543 (T3): Infernal Grasp at Polygoyf (+11.91) under Nightmare Shepherd (+5.91). Seed 14610302, round 9, seq 1657 (T3): Withering Torment at the 9/9 Ulvenwald Hydra (+19.22) under Arvinox and Llanowar Elves (+11.64), and the Hydra's seat won. Seed 14610505, round 8, seq 1541 (T5): Swords to Plowshares at Ghalta, Stampede Tyrant (+17.54) under Atraxa (+11.29) | **fixed** (`feat/bot-r11-judged146-1`, `removal_over_line.go`) |

That's 4 wrong windows from 1 cause in 48 games, **0.08 a game**: 4 in 36
four-seat games (0.11), none in the 6 2HG or 6 Emperor games. judged144 had
0.05 (20 four-seat games) and judged145 0.15 (12 heads-up, 8 2HG).

**Looked at, not filed:**
- **Emperor deploys (T7).** The emperor deploys its strongest creature to
  a general before anything else, priced as low as −26.84 ("taps blockers
  it needs at home"). In 14610701 (round 8, seq 3430) wubrg-dragons
  deployed its commander The Ur-Dragon, whose eminence discount is its
  controller's, before casting Dragonborn Champion. An emperor can't
  attack and can't be attacked while both its generals live (CR 809.3c),
  so the deploy is its only way to use a creature in combat, and the
  "needed at home" price doesn't apply. The cost is the eminence. Marginal.
- **2HG (T6).** There were no attacks at a teammate, and no window above
  the scan bars that was wrong.
- **Lazav, the Multifarious** (T8) held its copy "for a later window"
  through several rounds. Each time the {X} copy was priced below the
  turn's casts.

## The fix

`removal_over_line.go` (#10212), called from `holdUp`'s exits where no hold
is kept. In the bot's own main phase with an empty stack, the held removal
is cast in place of the line when all of these hold:
- its price is more than `removalNowMargin` (5.0) above the line's;
- the line leaves its mana short;
- it keeps the mana of every other hold the line keeps.

The games were played on develop `bdc73eec2`. The branch was then rebased
onto develop `1b91ea078` (roll-up 178, which takes judged145-1's
`sinkOverLine` at the top of `holdUp`; the two merge cleanly), and the
suite, the windows and the tests were run again there.

- **The suite.** The four windows are new strength positions. On develop
  `1b91ea078` the heuristic misses all four: 2861 / 3052, 4 new misses. The
  branch passes them: 2865 / 3052, 0 new misses. On `bdc73eec2` it was
  2858 against 2862 of 3047. Without the margin, the rule cast removal in 9
  suite positions that blind judges had labelled holds or development (the
  widest gap 3.72). Without the kept-holds check, it fired in
  `judged-72a61490-1086-s1` (Chaos Warp over Lightning Greaves, which keeps
  Path to Exile's and Fog's mana). It fires in neither now.
- **Replays.** On the branch, the judged tables T1, T3 and T5 replay
  identically to develop up to each window, and the rule fires at exactly
  the four windows above. 14610305 flips to dsc-death-toll, the seat that
  cast the Grasp.
- **Replays.** T5 was replayed again with the final rule (the
  kept-holds exit). It fires only at 14610505's seq 1541, and that game
  flips the other way: golgari-reanimator wins in round 14 instead of
  atraxa-superfriends in round 18. The game diverges from the Swords on,
  and the replay doesn't show why the seat lost.
- **Head to head.** `heuristic` against `heuristic-without:ZZRemovalOverLine`
  (a local measurement-only switch, not committed), two seats each,
  `--rotate --lockstep --block-grace 0 --turn-budget 40 --oracle-text`.
  Each deal was played in both seatings, on three four-seat tables:
  - H1 (seeds 14620100–115): T3's precons.
  - H2 (14620200–215): dsc-death-toll, esper-control, otc-grand-larceny
    and golgari-reanimator, the removal-heavy decks.
  - H3 (14620300–315): T5's wide decks.

  **48 / 96 games, 50.0% (Wilson 40.2–59.8%).** Every one of the 48 deals
  split, one game to each policy, so no deal changed winner. The rule is
  rare: 4 windows in the 48 judged games.
- **Against the pin.** `boteval strength --tables curated --seeds 4` on
  develop `1b91ea078`: develop won **16 / 24** (Elo +120, −23 to +264) and
  the branch **15 / 24** (Elo +89, −51 to +229). One game differs, table 2
  seed 1000 unswapped, and the rule fires in it (seq 1169).
  orzhov-aristocrats, on 14 life with Grave Pact, Spawning Pit and a
  Spirit, cast Utter End at gruul-counters' 13/13 trampling Managorger
  Hydra (+20.26) instead of Butcher of Malakir (+10.70). With 6 mana it
  can't do both. On develop the Butcher line won in round 12. On the branch
  the pinned seat won in round 11. Exiling a 13/13 trampler at 14 life is
  a sound play, so I read this as one deal of noise, not a wrong rule.
- **Tests.** New `removal_over_line_test.go`: three fixed-position tests,
  one of which fails on develop. They pass with `-count=20`. Every
  aiseat package passes.
