package effects

import (
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Colours chosen as a card was drafted (Regicide, Paliano, the High
// City; #6102, CR 905.2b): the draft notes each one for the card's
// drafter, and these read them. Outside a draft no colour was chosen.

// DraftChosenColors is every colour chosen as `player` drafted cards named
// `card`, each once, in WUBRG order. Caller must hold g.mu.
func DraftChosenColors(g *game.Game, player uuid.UUID, card string) []string {
	var out []string
	for _, col := range []string{"W", "U", "B", "R", "G"} {
		for _, n := range g.DraftNotesFor(player, card, game.DraftNoteColor) {
			if slices.Contains(n.Values, col) && !slices.Contains(out, col) {
				out = append(out, col)
			}
		}
	}
	return out
}

// OfAChosenColor is a target restriction, "that's one or more of the
// colors chosen as you drafted cards named `card`": `caster` is the
// "you", and the creature's own colours are read. Read as the target is
// chosen and again as the spell resolves (CR 608.2b).
func OfAChosenColor(card string) CardPredicate {
	return func(g *game.Game, caster uuid.UUID, c game.Card) bool {
		for _, col := range DraftChosenColors(g, caster, card) {
			if c.HasColor(col) {
				return true
			}
		}
		return false
	}
}

// ProducedAChosenColor is "Add one mana of any color chosen as you drafted
// cards named `card`": a pick among the chosen colours, and no mana when
// none was chosen (ProducedFunc's "" adds nothing).
func ProducedAChosenColor(card string) func(g *game.Game, controller, _ uuid.UUID) string {
	return func(g *game.Game, controller, _ uuid.UUID) string {
		cols := DraftChosenColors(g, controller, card)
		if len(cols) == 0 {
			return ""
		}
		return "{" + strings.Join(cols, "|") + "}"
	}
}
