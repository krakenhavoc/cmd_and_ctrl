# A counter's sacrificed creature is a sacrifice (#7976, S75)

Flare of Denial may be cast by sacrificing a nontoken blue creature
instead of paying its mana cost. That alternative cost was priced like
Force of Negation's pitched card, at the creature's board price
(`fuelValue`'s `permanentValue`). With `Config.AltCostSacrificeLoss`
(`alt_cost_sacrifice.go`), an alternative cost whose card half is
`sacrifice_options` changes three things:

- It charges each of the bot's permanents it sacrifices at
  `sacrificeLoss`, less the chance the permanent dies anyway, as an
  additional cost's sacrifice is charged. That is the untapped body and
  the card, plus `CommanderBonus` and the recast's tax for its own
  commander.
- A counter credits no save of a permanent its own cost sacrifices
  (`st.altPaid`, read in `counterThreatOf`).
- `keepsCounter` counts each nontoken permanent sacrificed as a second
  card spent.

In bot74's games the bot did two things the switch now stops:

- 7400404 turn 4: it sacrificed Faerie Mastermind to counter the
  Infernal Grasp aimed at that Mastermind (+0.60 over a pass).
- 7400203 turn 5: it sacrificed its tapped commander, Dragonlord Ojutai,
  to counter an Imperiosaur (+3.48). The recast was countered the next
  turn, and the seat died.

Dread Return's flashback ("sacrifice three creatures") is priced by the
same line. `heuristic-without:AltCostSacrificeLoss` seats the heuristic
without the switch; `BaselineConfig` leaves it off.
[Measurement](../bot-measurements/7976-a-counters-sacrifice-is-a-sacrifice.md).
