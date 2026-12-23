# A counter before a salvage of the commander (#7324, S75)

**`Config.SalvageYieldsToOwnAnswer`** (`salvage_answer.go`;
`heuristic-salvageoveranswer` turns it off). #3615's data31 round found it.
Wide 53101 B, turn 4: dimir-ninjas cast Pongify at its own commander
Yuriko (+3.15) under an Assassin's Trophy while it held Arcane Denial and
Counterspell (+2.51 each). It was one of roll-up 34's eight pin-ward flips
on the standard deals. With the switch on, the salvage of the bot's own
commander is not priced while a cast on offer targets the removal's spell
alone, so the bot counters the Trophy, and 53101 B goes back to a win for
today's bot.

A first cut yielded for every permanent. In the head to head's 311012 it
took Swan Song (+2.84, a 2/2 Bird for the caster) over Rapid
Hybridization at its own Prosperous Thief (+3.15) and lost that deal in
both seatings, so the switch covers the commander only.

Decks come from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened. Lockstep, rotation, `BlockGrace` off. Measured on
develop `47c6ad6ab` (roll-up 35) plus the change.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-salvageoveranswer`, `--tables all` | 310000–310015 | 160 | 79 / 81, 49.4% (41.7–57.0), Elo −4 | 0 / 1, 79 split |
| the same, three tables with dimir-ninjas, esper-control, azorius-counters and simic-ramp | 311000–311015 | 96 | 48 / 48, 50.0% (40.2–59.8), Elo +0 | every pair split |
| `boteval strength --seeds 8` against the pin, branch and develop | 1000–1007 | 48 | 28 / 20 on both, 58.3% (44.3–71.2), Elo +58; all 48 games the same winner and turn | 7 / 3, 14 split |
| strength suite | | 1514 | 1302 on both (pin 538), the same 212 misses | |

The one deal lost both ways, 310010 (jund-landfall, atraxa-superfriends,
group-hug, dimir-ninjas), first differs at turn 4's end step, where one side casts
Brainstorm to avoid a cleanup discard and the other passes. It is not a salvage
decision. The switch had changed the price of Rapid Hybridization at
group-hug's commander under Swords to Plowshares on turn 3 (Swan Song was
chosen either way), and the held-card memo that the end step reads carried the
difference. The games cannot tell the switch apart. It is kept for the decision
it fixes. `TestSalvageYieldsToTheBotsOwnCounter` fails with it off, and
`TestSalvageStandsWithoutACounter` and
`TestSalvageOfANonCommanderStillWeighsTheCounter` are the controls.
