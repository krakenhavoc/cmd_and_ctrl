# Mana auto-pay never spends

The bot pays for its casts only through the engine's auto-tapper, and never
floats mana by hand. The auto-tapper leaves some mana abilities out of every
plan: one with a rider it can't read (Hourglass of the Lost's "{T}: Add {W}. Put
a time counter on this artifact."), and one whose cost or output asks the player
something (Spectral Searchlight's chosen player, an exert, a sacrifice of another
permanent). The cast gate counts no mana from such a row, so a cast that needs it
is never offered.

The server marks these rows `auto_tap_skips` ([protocol.md](../protocol.md),
#8121). The mark is the auto-tapper's own test: `game/autotap_shape.go` holds what
it refuses by the ability's shape, and both the pickers and the view call it.

With `Config.DropOpaqueRiderMana` (on, `opaque_rider_mana.go`) the policy reads
such a row on its own cards as one that adds no mana (`adds_no_mana`). That covers
its battlefield, its hand and command zone, and a pending choice's options. Every
reader of [the mana model](the-mana-model.md) already leaves such a row out: the
turn plan, the [sources kept for the next cast](6677-which-sources-pay-for-a-cast.md),
the ramp price and the mulligan.

- **The row stays on the card.** Without its first row, Glittering Stockpile would
  look like a one-shot that costs no card to cast (#6666).
- **An opponent's rows are untouched.** A person can tap theirs by hand, so it still
  counts as their open mana.

Before this, seed 10010503 planned Hourglass of the Lost, then Aethersphere
Harvester with the Hourglass's {W} as the third mana. The Harvester was never
offered, and the bot passed with two lands untapped.
`heuristic-without:DropOpaqueRiderMana` turns it off.
