package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d053_helpers.go — shared by the Onslaught gap batch d053 (#5610).

// OldD053CountOnBattlefield is "the number of <subtype>s on the battlefield":
// every permanent of any player with the creature type, read through the
// layered view (a changeling counts, CR 702.73a). `viewer` is the
// controller of the counting spell: at an Emperor table it sees only the
// permanents within its range of influence (CR 801.11, #9490).
func OldD053CountOnBattlefield(g *game.Game, viewer uuid.UUID, subtype string) int {
	return CountSeenOnBattlefield(g, viewer, func(c game.Card) bool { return c.HasSubtype(subtype) })
}
