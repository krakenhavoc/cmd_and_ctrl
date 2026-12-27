# A counterspell boosts the table leader, as removal does (#9287, S75)

**Change.** `Config.AnswersByThreat` (`answer_threat.go`; off in `BaselineConfig()`
and with `heuristic-without:AnswersByThreat`). A counter at a permanent spell
(`counterThreatOf`), a counter at a reanimation (`reanimatedThreat`) and a
Terastodon-style destroy-for-a-token (`destroyForTokenValue`) now take
`removalSeatBoost`: the table threat model's leader gets `LeaderBoost`, graded by
`GradeLeaderBoost`, the same as a removal pick since #6719. Before, they boosted
`Weights.Threat`'s leader. That function counts the life a seat has lost and none of
its combat power, so it can name a seat on 6 life behind a row of walls while a seat
on 40 swings fliers at the table.

**Where it fires.** The audit tables were lockstep, `--rotate --block-grace 0
--turn-budget 40 --pressure`, all four seats heuristic, with the `work/s82-cards`
dump and its 35 `reversible_card` printings flattened:

| seeds | decks |
|---|---|
| 25600100–111 | gruul-counters, mono-white-weenie, golgari-reanimator, mono-red-aggro |
| 25600200–211 | otc-desert-bloom, lcc-explorers-of-the-deep, lcc-ahoy-mateys, otc-most-wanted |
| 25600300–311 | esper-control, izzet-spellslinger, mono-blue-artifacts, wubrg-dragons |
| 25600400–411 | izzet-spellslinger, simic-ramp, atraxa-superfriends, jund-landfall |

In the 12 games of 25600300–311 the bots saw 1,426 opponent spells on the stack. The
two leaders differed in 134 of those windows, and the counter's price moved in 110. For
example, on turn 6 of game `a2a95e9f`, a Sun Titan was priced 14.85 to counter on
develop and 9.90 with the switch on. Its caster was `Weights.Threat`'s leader but not
the table's.

Replaying the 59,731 logged decisions with two or more moves from all 48 games changes
one decision. In game `a7a5ef03` of 25600400–411, on turn 9, seat 1 casts Swan Song at
the table leader's Garruk's Uprising (+1.60), where develop passed.

**Games.**

| run | tables | seeds | result |
|---|---|---|---|
| head to head against `heuristic-without:AnswersByThreat` | the three tables below, both seatings | 1000–1007 | 24 / 48, 50.0% (36.4–63.6%), Elo +0; pairs: 0 won both ways by either side, 24 split |
| develop against the pin `7f9090ce8b6f` | curated | 1000–1003 | 14 / 24, 58.3% (38.8–75.5%), Elo +58 |
| branch against the pin | curated | 1000–1003 | 14 / 24, the same 24 games as develop |

The head-to-head tables were esper-control, izzet-spellslinger, mono-blue-artifacts and
wubrg-dragons; izzet-spellslinger, simic-ramp, atraxa-superfriends and jund-landfall;
and esper-control, simic-ramp, mono-red-aggro and golgari-reanimator. The turn budget
was 40, and there were no stalls.

**Strength suite.** 2769 of 2960 on develop and on the branch, with the same 191
misses and 0 new ones.

**A level table.** With `GradeLeaderBoost`'s near-tie half, a seat that leads by a
hair gets about no boost. On develop, a counter at a level table gave a seat 1.5 just
for coming first in seat order. Two tests had their control case resting on that tie
break: `TestFlareKeepsOffSacrificingTheCommander` and
`TestArcaneDenialKeptOffAnEquipmentForAnEmptyHand`. In each, seat 1 now has a Craw
Wurm, so it leads the table and the control still counters.

**Left as they were, on measurement.**

- An attack at a planeswalker (`attack_walker.go`). With the table leader's boost,
  `judged-02a5dffd-1664-s1` became a new miss: Yuriko attacked Nissa for 1 loyalty
  instead of an open player, which would have given her reveal trigger.
- Graveyard denial for spare mana (`mana_sink.go`). In the 24 replayed games of
  25600100–211 it only turned a growing Lion Sash's activation into a pass.
- Damage at a player (burn, drains, Curses) keeps `Weights.Threat`, which answers
  "whom can I kill".

**What the games can't show.** The two leaders seldom differ when a counter is held, so
the games rule out a large regression and little else. The switch is kept because it
makes a counter and a removal spell agree on whose threat they answer, which
`TestACounterIsWorthMoreAtTheTableLeadersSpell` pins.
