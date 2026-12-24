# A dead Food, and the Greaves back on the commander (#7626, S75)

Three judged positions, three causes.

- `judged-db6f0673-1842-s0`: `Config.ShieldCommanderAfterCombat`
  (`shield_commander.go`). In the second main phase Lightning Greaves move from
  a Birds of Paradise to the commander. The position passes.
- `judged-803493ee-2548-s2`: `Config.ReadLifeGainLock` (`gain_lock.go`), and
  Trading Post's draw row declares its draw. Under Rampaging Ferocidon a Food
  costs 0.15 to sacrifice. The frozen view predates both the Food's declared
  life (#7080) and the declared draw, so it stays a known miss;
  `TestADeadFoodBecomesACardPosition` plays the same board with both, and fails
  with the switch off.
- `judged-ef3707ec-1685-s2`: not changed. The judge wants Loran of the Third
  Path's draw, for the bot's own Consecrated Sphinx and Smothering Tithe. It is
  priced at −1.80: 0.30 for the bot's card (its hand of nine is over the limit),
  −1.80 for the opponent's card and −0.30 for the tap. The bot does not credit
  its own opponent-draw triggers on a targeted draw. By hand, crediting them
  here adds about 1.10 (two Sphinx cards at the overflow price, one Treasure),
  which is still below the pass.

Games are lockstep, with rotation and turn budget 60. The tables are
gruul-counters, mono-green-stompy, boros-voltron, wubrg-dragons (Greaves or
Boots) and lcc-veloci-ramp-tor, blc-squirreled-away, mkc-deadly-disguise,
blc-animated-army (Ferocidon, Trading Post, Greaves or Boots).

| run | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-without:ReadLifeGainLock+ShieldCommanderAfterCombat` | 7626000–7626007 | 32 | 17 / 15, 53.1% (36.4–69.1), Elo +22; deal pairs 1 / 0 / 15 split |
| against the pin | 7626100–7626103 | 16 | 11 / 5, 68.8% (44.4–85.8), Elo +137; pairs 3 / 0 / 5 |

Suite: 2173 of 2637 (pin 787), one known miss fewer, no new miss.

The games can't tell the switches from noise: 15 of 16 deals split. How often
either rule fired in them was not counted, and Trading Post's declared draw is on
both sides. They are kept for the positions, with no regression seen.
