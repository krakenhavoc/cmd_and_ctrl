package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Cards exiled before the game with a card's "before you shuffle your
// deck" text, read back (Arcane Savant, Caller of the Untamed, Volatile
// Chimera; #6102, game/draft_pregame.go). Outside a draft nothing was
// exiled.

// SavantPregame is Arcane Savant's "exile an instant or sorcery card you
// drafted that isn't in your deck".
func SavantPregame() *game.DraftPregameExile {
	return &game.DraftPregameExile{InstantOrSorcery: true}
}

// CreaturePregame is "exile a creature card you drafted that isn't in your
// deck" (Caller of the Untamed), or with atLeast 3 "three or more creature
// cards" (Volatile Chimera).
func CreaturePregame(atLeast int) *game.DraftPregameExile {
	return &game.DraftPregameExile{Creature: true, AtLeast: atLeast}
}

// DraftExiledWithName is the cards `player` exiled before the game with
// cards named `card` that are still in exile. Caller must hold g.mu.
func DraftExiledWithName(g *game.Game, player uuid.UUID, card string) []uuid.UUID {
	return g.DraftExiledWith(player, card)
}

// DraftExiledWithManaValue is those of them whose mana value is x.
func DraftExiledWithManaValue(g *game.Game, player uuid.UUID, card string, x int) []uuid.UUID {
	var out []uuid.UUID
	for _, id := range g.DraftExiledWith(player, card) {
		if c, ok := g.LookupCardForEffect(id); ok && c.ManaValue() == x {
			out = append(out, id)
		}
	}
	return out
}
