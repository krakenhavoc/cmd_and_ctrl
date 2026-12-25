# How a searched land enters (#6634, S75)

`landColorFit` prices a searched land by its colours alone, so a fetch
with Infernal Grasp in hand and only a Mountain untapped took Raffine's
Tower (three colours, enters tapped) over Underground Sea, and the Grasp
could not be held up (`judged-7d148c25-702-s1`). A search prompt's
options now carry each card's `purpose`, as a hand card's do, so the
policy can read `land_entry`. With `Config.SearchUntappedLands` (on,
`search_entry.go`) a land that enters tapped by its own text costs the
gap between `Weights.ManaSource` and `Weights.TappedManaSource`, the
price `putGain` charges a land put onto the battlefield tapped, and one
that enters untapped and makes a card in hand castable earns the 0.25
bonus the land drop gives it ([Land-drop order](4317-land-drop-order.md)).
A land whose entry is conditional (a shock land) gets neither. The view
does not say where the search puts the card, so a search that puts every
land onto the battlefield tapped (Evolving Wilds) is priced the same
way. `BaselineConfig()` turns it off; `heuristic-tappedfetch` seats
today's heuristic without it. The measurement is in
[the measurement](../bot-measurements/6634-how-a-searched-land-enters.md).
