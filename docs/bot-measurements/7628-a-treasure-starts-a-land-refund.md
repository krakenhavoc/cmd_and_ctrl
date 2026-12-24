# A Treasure starts a spell that untaps lands (#7628, S75)

judged36 (`judged-8dd0799e-1488-s1`, seed 950410, izzet-spellslinger,
round 8): every land tapped, Mind Stone and a Treasure open. The bot spent
the Treasure's blue on Rapid Hybridization, which left Mind Stone's {C} and
no way to cast Frantic Search. The Search costs {1}{U} under Archmage of
Runes and untaps three lands, which pay for the Hybridization and two mana
more. The seven cards discarded at cleanup are not the cause: the better
line draws more cards, and what it gains is the mana to cast them.

The turn plan never saw that line, because its mana model leaves one-shot
mana out (ADR 0136, "Out of scope"). `Config.PlanOneShotRefunds`
(`plan_oneshot_refunds.go`) lets one-shot mana help pay for one spell that
untaps lands, cast first, when nothing else pays for the set and the lands
sure to come back are at least that spell's whole cost. A Treasure still
counts for nothing else in the plan. `heuristic-without:PlanOneShotRefunds`
seats the switch off.

**The frozen position stays a known miss.** Its view predates
`refunds_lands` (#6767), so nothing in it says the Search untaps anything.
With the field stamped in memory, as the server sends it now, the bot plans
Frantic Search, Rapid Hybridization, Electrostatic Field (+5.01, against
+4.49 for the Hybridization alone).
`TestTreasureStartsFranticSearch7628WithItsRefundStamped` holds that, and
fails with the switch off. The same stamp in memory on the 82 strength
positions with such a card in a visible hand changes only this one, switch
on against off.

Measured on develop `cdb6d8717` plus the change, decks from the
`all-cards.json.gz` dump on `work/s82-cards` with its 35 `reversible_card`
printings flattened and its art-series rows dropped, lockstep, rotated,
both seatings, turn budget 60, Wilson 95% intervals. The two tables are
izzet-spellslinger, otc-quick-draw, simic-ramp, dimir-ninjas and
izzet-spellslinger, azorius-counters, group-hug, otc-grand-larceny.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-without:PlanOneShotRefunds` | 7628000–7628005 | 24 | 12 / 12, 50.0% (31.4–68.6), Elo +0; pairs 0 / 0 / 12 split |
| the same deals with the switch off on both sides | 7628000–7628005 | 24 | the same winner in all 24; one game (7628000, table 0) ends on turn 13, not 12 |
| `boteval strength` on the curated tables against the pin | 7628500–7628501 | 12 | 7 / 5, 58.3% (32.0–80.7), Elo +58 |
| strength suite, positions as captured | | 2637 | 2172 pass (pin 787), 465 known misses, no new miss |

The control shows the switch changed at least one game and no winner. It
cannot show a game that changed but ended on the same turn. The board is
rare, so these games say nothing about strength beyond finding no
regression. The change is kept because it removes a clearly wrong decision.
