package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f035_helpers.go — S82 gap7 batch f035 (#6479).

// NamedCard is "a card named <name>": the card's name as it is now (CR 201.2).
// Phyrexian Scrapyard's "Sacrifice three lands named Phyrexian Scrapyard".
func NamedCard(name string) CardPredicate {
	return func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return game.PermanentHasName(c, name) }
}
