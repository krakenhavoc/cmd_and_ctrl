package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam8_12_helpers.go — shared readers for the S82 gap8 g024 cards on
// seam S8-12 (#6479).

// PlayerHasAConspiracyInCommand reports whether the player has a conspiracy
// card in their command zone (CR 315.2-315.3; ADR 0227 keeps them in the
// player's Emblems container), face up or, for a hidden agenda, face down.
func PlayerHasAConspiracyInCommand(g *game.Game, player uuid.UUID) bool {
	p := g.PlayerByIDForEffect(player)
	if p == nil || p.Emblems == nil {
		return false
	}
	for _, c := range p.Emblems.Cards {
		if game.IsConspiracy(c) {
			return true
		}
	}
	return false
}
