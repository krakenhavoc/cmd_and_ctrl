# A graveyard's dredge engines (#6900, S75)

`Config.ExileReadsDredge` (`land_text.go`, `target_outcomes.go`, on; off in
`BaselineConfig` and the arena's `heuristic-nobogdredge`). A graveyard card
with dredge carries its N on the wire (`CardView.dredge`). Bojuka Bog's
land drop adds 0.08 per point of dredge in the fullest opposing graveyard
to the reanimation targets `LandDropReadsText` already counts (Stinkweed
Imp's dredge 5 is 0.40, Sheoldred's price; the sum stays capped at 1), and
`graveyardHateValue` adds the same per point when it picks the graveyard a
hate effect exiles.
