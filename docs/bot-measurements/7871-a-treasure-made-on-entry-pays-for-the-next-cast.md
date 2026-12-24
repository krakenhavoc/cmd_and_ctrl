# A Treasure made on entry pays for the next cast (#7871)

`Config.PlanEnterTreasures` (`plan_treasures.go`) lets the turn plan spend
the Treasures a permanent makes as it enters on the casts after it, in a set
nothing else pays for (see [bot.md](../bot.md)). The server declares the
number (`ability_rows[i].enters_treasures`), read off the row's effect: 29
catalog cards declare one. `heuristic-without:PlanEnterTreasures` seats the
switch off.

**The judged position stays a known miss.** `judged-6057c064-786-s1` has five
lands' mana and a Treasure already on the battlefield. The plan leaves that
Treasure out (ADR 0136, "Out of scope"), so the lands and Prosperous
Innkeeper's own Treasure make six of the seven mana. Its frozen view also
predates the new field, but stamping it in memory changes nothing. With the
field stamped and the Treasure replaced by a Forest, the bot casts the
Innkeeper first with the switch on and Twinblade Assassins with it off.
`TestTheInnkeepersTreasurePaysForTheNextCreature` holds that window.

Measured on develop `c478a8b8cc` plus the change, lockstep, rotated.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-without:PlanEnterTreasures` on mono-red-aggro, lcc-ahoy-mateys, otc-most-wanted, blc-animated-army and wubrg-dragons, mono-red-aggro, blc-family-matters, lcc-ahoy-mateys, both seatings | 7871000–7871005 | 24 | 12 / 12, 50.0% (31.4–68.6), Elo +0; pairs 0 / 0 / 12 split; no stalls |
| four of today's bot on mono-red-aggro, lcc-ahoy-mateys, wubrg-dragons, blc-animated-army, every decision logged | 7871500–7871511 | 12 | 15 windows with a cast of Rapacious Dragon, Rain of Riches or Ramirez DePietro in them |
| strength suite (`TestStrengthSuite`) | | | passes: no newly missed position |

The 15 windows were decided again from the log with the switch on and off. 7
changed: 5 cast the Dragon or Rain of Riches and then a second spell the lands
could not pay for, one cast Ramirez before Arcane Signet where the two-turn
comparison took the Signet first, and one held Chaos Warp's mana with the
Dragon cast first. In one of the 5 (game `18c8e4`, turn 8) the plan, Rapacious
Dragon and then Dragonlord Dromoka, goes ahead of an Infernal Grasp that the
switch-off bot cast first to add to a kill. Any chosen plan outranks that
rule, whatever pays for it.

The games are too few to show a gain or a small loss. The change is kept
because it stops a cast being stranded, with no regression seen in the games
or the suite.
