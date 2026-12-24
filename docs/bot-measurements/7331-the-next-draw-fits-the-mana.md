# The next draw fits the mana (#7331, S75)

`Config.DrawFitsMana` (`draw_fit.go`) prices the bot's next draw by the
lands it holds and what it can reach
([bot.md](../bot.md#pending-choice-answers-3615-s75)); scry, surveil, explore
and the card left on top of the library all read it. Off, as the arena's
`heuristic-drawfitflat`, a surveil keeps a Swamp for a ten-drop three mana
away, a rock on ten sources and a ten-drop on seven.

Seven known misses pass and leave `known-misses.txt`:
`judged-f26ce41e-1830-s2`, `judged-7adec31c-825-s0`,
`judged-6bf484b6-633-s1`, `judged-79991f63-2604-s2`,
`judged-81a7b2eb-956-s1`, and, off the same price, the scry
`judged-bdb7bd48-426-s3` (#3615) and the Brainstorm order
`judged-ea93e63b-810-s3` (#6764). No position is newly missed: 2099 of
2549 against 2092 with the switch off (pin 767). `draw_fit_internal_test.go` replays six of
them with the switch on and off and pins the draws that stay wanted.

Four of the issue's windows are still missed. They need something other
than the mana: `judged-45586775-1547-s1` (Arcane Signet now goes, Ugin's
Mastery is still priced as a four-mana permanent), `judged-1ae1fb6d-1552-s3`
(one-mana removal is priced under an unknown card),
`judged-ee4d0c2f-2194-s3` and `judged-a55be65c-2266-s3` (what a creature in
the graveyard is worth to Mirko and to Charnel Serenade).

The surveil tables of the first rows are mkc-revenant-recon, boros-voltron, jund-landfall,
mono-blue-artifacts; and wubrg-dragons, otc-quick-draw,
dsc-miracle-worker, otc-grand-larceny.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-drawfitflat`, the two surveil tables, both seatings, rotated, lockstep | 7331000–7331007 | 32 | 14 / 32, 43.8% (28.2–60.7), Elo -44; pairs 0 / 2 / 14 split |
| the same on fresh seeds, run because of that result | 7331400–7331411 | 48 | 23 / 48, 47.9% (34.5–61.7), Elo -14; pairs 0 / 1 / 23 split |
| the same on a rebuilt branch (develop `30d304d08` with `feat/bot-r11-data52-1`) | 7331600–7331607 | 32 | 16 / 32, 50.0% (33.6–66.4), Elo +0; pairs 0 / 0 / 16 split |
| the surveil tables against the pin, today's bot, then `--current heuristic-drawfitflat` | 7331200–7331204 | 20 | 12 / 20 on both |
| `boteval strength --seeds 4` against the pin, today's bot, then the switch off | 1000–1003 | 24 | 15 / 24, then 14 / 24 with the switch off |
| **registered in advance, after the fix below**: head to head against `heuristic-drawfitflat`, eight tables of scry, surveil and explore decks | 7331800–7331815 | 256 | 130 / 256, 50.8% (44.7–56.8), Elo +5; pairs 5 / 3 / 120 split |

The first three head-to-heads together were 53 of 112, 47.3%
(38.3–56.5), and all three deals one policy won from both seatings went
to the old price. Replaying those three with both prices logged at every
prompt found the first choice where the new price changed its own seat's
pick:

- 7331003 (Aminatou, turn 9, six sources): Mind Stone to the graveyard,
  so The Master of Keys was drawn. Not a worse pick.
- 7331006 (Mirko, turn 5, five lands): Connive // Concoct to the
  graveyard. **A fault.** A split card's mana cost joins both halves, so a
  castable four-mana half was read as nine mana. `castCost` now reads the
  cheapest face the bot could cast. The same look found that the
  exception for cycling never fired: a library card's view lists the
  keyword but not its `zone_abilities`. It reads the keyword now.
- 7331407 (Mirko, turn 5, six lands and one in hand): Ancient Stone Idol
  to the graveyard. Probably worse with three creatures to attack with,
  since the Idol costs {1} less for each attacker. Not fixed: the view
  doesn't say what a card takes off its own cost, nor that a library card
  has delve or improvise, so such cards still go too readily.

The 256-game run was fixed beforehand, tables, seeds and rule, on the
fixed code (develop `2f912f938`, before the clash and look-at-the-top
prices joined this one): ship on at least 48% of the games and no worse than 2:1 against
in the deals won from both seatings. It passes both. It shows no gain
either: 120 of the 128 deals split, so the deck won whoever held it. The
switch is on for the seven suite positions. The eight tables:

1. mkc-revenant-recon, azorius-counters, lcc-explorers-of-the-deep, simic-ramp
2. dsc-jump-scare, dsc-miracle-worker, mkc-deep-clue-sea, mkc-blame-game
3. mkc-revenant-recon, dsc-jump-scare, blc-family-matters, mono-black-aristocrats
4. azorius-counters, dsc-miracle-worker, mkc-deep-clue-sea, lcc-explorers-of-the-deep
5. mkc-revenant-recon, dsc-miracle-worker, mkc-blame-game, m3c-tricky-terrain
6. azorius-counters, dsc-jump-scare, lcc-explorers-of-the-deep, orzhov-aristocrats
7. mkc-revenant-recon, mkc-deep-clue-sea, dsc-jump-scare, simic-ramp
8. azorius-counters, dsc-miracle-worker, lcc-explorers-of-the-deep, blc-family-matters
