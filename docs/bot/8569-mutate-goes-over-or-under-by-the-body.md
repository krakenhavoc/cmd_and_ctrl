# Mutate goes over or under by the body it leaves (#8569, S75)

`Config.PriceMutateOverUnder` (on, `mutate_pick.go`) answers the bot's own
mutate question, "Mutate: put X over or under Y?" (CR 702.140c). The merged
creature has the topmost component's characteristics and every component's
abilities, so the answer decides whose printed power, toughness, name and types
the creature keeps.

- **Over** is priced at the mutating card's printed body, at the body weights.
- **Under** is priced at the host's printed body.
- **Over** is also charged the bot's other permanent with the same legendary
  name, which the legend rule takes once the merged creature has that name.
- A face-down host, or a question whose spell or host isn't in the view, keeps
  the old answer.

Before this, both answers were unrecognised and Over always won. In data116's
seed 11600903, turn 11, a Planechase plane's granted mutate put Llanowar Elves
over Trostani, Selesnya's Voice, and the bot's commander became a 1/1.
`heuristic-without:PriceMutateOverUnder` seats today's heuristic without it.
