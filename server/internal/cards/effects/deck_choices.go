package effects

import (
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// deck_choices.go — S82 seam S9-07 (#6479, owner answer Q7 (a)): card
// abilities that read the choice the owner made for the card while building
// the deck (game.Card.DeckChoices, stamped by the deck importer from the
// row's "{choice: ...}" marker, deck/deck_choices.go).

// ProducedDeckChoiceColors is the ProducedFunc for "{T}: Add one mana of
// either of the circled colors" (Cryptic Spires) and "{T}: Add one mana of
// the chosen color" (Unknown Event Shores): one mana of any colour the deck
// choice names. A card whose deck named none adds nothing, as an uncircled
// card would; the source still taps.
func ProducedDeckChoiceColors() func(*game.Game, uuid.UUID, uuid.UUID) string {
	return func(g *game.Game, _, source uuid.UUID) string {
		var colors []string
		for _, c := range g.DeckChoicesForEffect(source) {
			if slices.Contains(game.AllColors, c) {
				colors = append(colors, c)
			}
		}
		if len(colors) == 0 {
			return ""
		}
		return "{" + strings.Join(colors, "|") + "}"
	}
}
