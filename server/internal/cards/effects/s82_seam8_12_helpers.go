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

// MiseNamed is Mise once the nonland card name (the tail's Word) is known:
// reveal the top card of your library; if it has the chosen name, draw three
// cards. An on-disk key: never renamed, never reused.
var MiseNamed = CardTail("card-name/s82-gap8-g024-mise", func(ctx *Context, o game.TailOutcome) error {
	revealed := ctx.Game.RevealTopOfLibraryForEffect(ctx.Controller(), ctx.Source(), 1, "Mise — reveal the top card of your library")
	if len(revealed) == 0 {
		return nil
	}
	top, ok := ctx.Game.LookupCardForEffect(revealed[0])
	if !ok || !game.CardNameMatches(top, o.Tail.Word) {
		return nil
	}
	return DrawCards{N: 3}.Apply(ctx)
})
