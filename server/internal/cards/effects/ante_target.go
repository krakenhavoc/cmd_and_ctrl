package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// ante_target.go — "target card in the ante" (Darkpact, S82 seam
// ante-target-card, #5458).
//
// CR 400.1: "Some older cards also use the ante zone." C2 never plays
// for ante (owner decision #5724, docs/adding-cards.md "Ante cards"), so
// no game here has an ante zone and nothing is ever in one. The clause is
// declared honestly over game.ZoneAnte, whose candidate set the engine
// always finds empty: the legal set is empty, the enumerator offers no
// cast, and an announce naming any card is refused (CR 601.2c, 601.2e).
// A spell that requires this target is therefore never cast here, which
// is exactly how the printed card plays in a game not played for ante.

// TargetCardInTheAnte is "target card in the ante". It admits no card in
// any game C2 runs: the walk over game.ZoneAnte finds no zone.
func TargetCardInTheAnte() *game.TargetSpec {
	return &game.TargetSpec{
		Mode:  "card_in_ante",
		Label: "target card in the ante",
		Zones: []game.ZoneKind{game.ZoneAnte},
		Min:   1, Max: 1,
	}
}
