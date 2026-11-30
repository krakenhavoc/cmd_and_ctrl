package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// DraftGuessedRight reports whether `player` guessed correctly for a card
// named `card` during the draft (Spire Phantasm, #6102, CR 905.2b): a
// guess note marked right. Outside a draft nothing was guessed. Caller
// must hold g.mu.
func DraftGuessedRight(g *game.Game, player uuid.UUID, card string) bool {
	for _, n := range g.DraftNotesFor(player, card, game.DraftNoteGuess) {
		if n.Right {
			return true
		}
	}
	return false
}
