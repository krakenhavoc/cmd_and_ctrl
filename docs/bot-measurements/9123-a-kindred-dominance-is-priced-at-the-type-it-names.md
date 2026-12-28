# A Kindred Dominance is priced at the type its caster names (#9123, S75)

**Change.** `Config.ChosenTypeSweepPricesPick` (`chosen_type_sweep.go`) is off in
`BaselineConfig()` and with `heuristic-without:ChosenTypeSweepPricesPick`. The bot's
own cast of a sweep that spares the creature type its caster names (Kindred Dominance,
Kindred Judgment, Crippling Fear, Raise the Palisade) used to be read as `Partial`, at
half of every creature. Now it is read whole, and the creatures of the type the bot
would name are spared. That type is the one `ChosenTypeKeepsMost` (#7756) names as the
spell resolves.

**Where it came from.** A board-wipe timing audit (bot254): 24 all-heuristic
four-seat games, seeds 25400100–25400603, lockstep, rotation. On seed 25400501, round
11, at 17 life, the Dominance would have kept Yuriko (a Ninja) and destroyed eight
opposing creatures, three of them commanders. It was priced at +3.59, and Fallen
Shinobi (+5.46) was cast instead. On round 10 it was +1.14, below Ledger Shredder
(+2.80). With the switch on, these are +12.48 and +5.68, and the Dominance is cast.

**A death it now sees.** A half share is no death, so `sweepDrainLoss` had never
charged a Partial sweep for an opponent's death drains. In #8272's pinned window
(bot129's seed 12901000, round 10, 14 life), the Dominance at +65.77 would destroy
fourteen creatures of the seat with Cauldron of Essence. That drain is the bot's whole
life, so the cast is refused now. #8272's test pins the ninja hold with the switch off.
The other Partial sweeps are #9144.

**Games.** `boteval strength`, lockstep, rotation, both seatings, turn budget 60, run
with three games at a time on a quiet machine. Wilson 95% intervals.

| against | tables | seeds | current wins | pairs (current / other / split) | stalls |
|---|---|---|---|---|---|
| `ChosenTypeSweepPricesPick` off | wide (both tables, which hold the three Dominance decks) | 9123000–9123015 | 31 / 64, 48.4% (36.6–60.4), Elo −11 (−95 to +73) | 2 / 3 / 27 | 0 |
| the pin `7f9090ce8b6f` | synthetic (default) | 1000–1003 | 14 / 24, 58.3% (38.8–75.5), Elo +58, the same games as develop `3eb667659` | 3 / 1 / 8 | 0 |

The 16 audit games on the tables that hold a Dominance deck all have the same winner
when replayed on the branch.

**Strength suite.** 2768 of 2959 before and after, with no new miss.

**A note on load.** An earlier head-to-head on the same tables ran beside four other
CPU-bound jobs, and four of its games hit the 10-minute wall clock. Under that load the
heuristic's decision deadline cuts its search, so the games are not the same deals. Re-run
alone with the switch on and with it off, the same deals end in 10 to 18 turns with no
stall. Its numbers are not used here.

**What the games can't show.** Sixty-four games rule out only a large regression. The
switch is kept because it removes two wrong prices that the unit tests pin:
`chosen_type_sweep_test.go` (the issue's window, cut down) and
`chosen_type_sweep_internal_test.go` (#8272's window). Each fails with the switch off.
