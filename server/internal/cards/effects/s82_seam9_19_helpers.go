package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam9_19_helpers.go — shared pieces of the GAP9 one-offs seam S9-19
// (counters and piles; batch h031, #6479).

// Kindred is "tribal permanent" / "kindred permanent": the Kindred card
// type, which Oracle text printed before 2024 calls Tribal. The type-line
// parser files the old word "Tribal" among the supertypes, so both places
// are read.
func Kindred() CardPredicate {
	return func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
		return c.HasCardType("kindred") || c.HasCardType("tribal") || c.HasSupertype("Tribal") || c.HasSupertype("Kindred")
	}
}
