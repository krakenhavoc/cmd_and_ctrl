# A fight at an opponent's creature reads its outcome under a damage payoff (#8429, data105)

data105 (#3615, round 11 A) measured `Config.FightPayoffReadsOutcome` on
develop `c34b051fa` (roll-up 107). Every run is lockstep with rotation, turn
budget 40, on the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened. See
[`../bot/8429-a-fight-under-a-damage-payoff-reads-its-outcome.md`](../bot/8429-a-fight-under-a-damage-payoff-reads-its-outcome.md).

| measurement | result |
|---|---|
| the audit's 24 games (as in #8428's measurement) | 3 Wayta fights, all by `lcc-veloci-ramp-tor` in 10520403 with an enrage row on its board, and all priced as removing the victim: Ripjaw Raptor 4/5 into a 6/6 (+13.15), Kinjalli's Sunwing 4/2 into a 7/7 (+4.51), Strong 13/13 into a 22/22 (+32.31). Each fighter died, and no victim did |
| head to head, `boteval strength --current heuristic --baseline heuristic-without:FightPayoffReadsOutcome`, four tables each with `lcc-veloci-ramp-tor` (beside `otc-desert-bloom, dsc-death-toll, m3c-creative-energy`; `mkc-deep-clue-sea, blc-family-matters, otc-most-wanted`; `dsc-endless-punishment, m3c-eldrazi-incursion, blc-peace-offering`; `mkc-revenant-recon, otc-grand-larceny, lcc-blood-rites`), seeds 10528000–007, both seatings, 64 games | 33 / 64, 51.6% (39.6–63.4%), Elo +11; deal pairs 1 / 0 / 31 split; `lcc-veloci-ramp-tor` won 11 of its 32 games with the switch and 10 of 32 without; 0 stalls |
| `boteval strength --tables curated --seeds 4` against the pin | as in #8428's measurement: identical to develop game by game (24 of 24) |
| strength suite | 2700 / 2906 on both, 0 new misses; the #7406 and #7694 Wayta tests pass as before |

The head to head is noise. Only one deck in it makes the fight, and only on
some turns. The fix is kept because it removes a clearly wrong price (a fighter
that can't kill its victim, priced as removing it) with no regression in the
games or the suite.
