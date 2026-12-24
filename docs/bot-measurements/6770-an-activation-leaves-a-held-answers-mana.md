# An activation leaves a held answer's mana (#6770, S75)

`Config.ActivationsKeepAnswer` (`activation_answer.go`; see
[bot.md](../bot.md)). judged42's `judged-187c1d3e-1088-s1` passes and leaves
`known-misses.txt`: with Counterpoint and Confirm Suspicions in hand on
five mana, the bot keeps Phyrexian Reclamation (+4.61) for the end step
before its turn. `activation_answer_test.go` holds the window, that end
step, an answer that stays payable, a card under threat in the graveyard, a
kill that beats the counterspell, a shield worth more than a small kill,
and a surveil in the bot's own main phase.

judged42's two other #6770 windows stay misses, because no answer is held
in them at the prices the hold code gives:

- `judged-6900c381-1341-s3` (Tocasia's Dig Site): Counterpoint costs five
  and the bot has four mana. The fifth is Millikin, whose row costs a mill
  and is not a mana ability, so neither the plan nor the auto-tapper pays
  with it.
- `judged-982a753d-1523-s0` (Mastery of the Unseen): Take the Bait is
  castable only in an opponent's combat, so it is not on offer in the
  bot's main phase and is no hold card. Priced as an attack-only shield it
  would still be worth nothing there: the boards reach 20 of the bot's 38
  life, and preventing 20 damage (2.40, less 1.20 for the card) is under
  `InstantThreshold`, so the bot would not cast it.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-without:ActivationsKeepAnswer` on four tables with mkc-revenant-recon (with dsc-miracle-worker, m3c-graveyard-overdrive, lcc-ahoy-mateys; izzet-spellslinger, mkc-blame-game, simic-ramp; izzet-spellslinger, dimir-ninjas, orzhov-aristocrats; mkc-deep-clue-sea, dsc-endless-punishment, blc-squirreled-away) | 7701000–7701007 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0; all 32 pairs split |
| `boteval strength --seeds 8` against the pin, develop `30d304d08` then the branch | 1000–1007 | 48 | 26 / 22 both, 54.2% (40.3–67.4), Elo +29; all 48 games the same winner on the same turn |
| strength suite, develop then the branch | | 2502 | 2052 → 2053, no new miss; the window above is the only pick that changes |

The window is rare and the games cannot tell the change from noise.
