package cardssh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Shove Aside — Sorcery {R} (Alchemy: Murders at Karlov Manor, S82 GAP7 f098,
// #6479):
//
//	"If you aren't the starting player, you may cast Shove Aside as though it
//	 had flash.
//	 Shove Aside deals 3 damage to target creature or planeswalker."
//
// The flash clause is Spec.FlashIf, judged for the caster as the cast begins
// (CR 601.3): true for every player but the one whose seat took the first turn
// of the game (g.StartingSeat). The damage is plain.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b7749034-08ae-420f-9259-f6927ef00226",
		Name:         "Shove Aside",
		Completeness: effects.CompletenessFull,
		FlashIf:      effects.FlashIfYou("if you aren't the starting player", shoveAsideNotStartingPlayer),
		Targets:      effects.TargetPermanent("target creature or planeswalker", effects.Or(effects.Creature(), effects.Planeswalker())),
		Purpose:      effects.ForTargets(effects.DamageToTarget(0, 3)),
		OnResolve:    effects.DamageToFirstTargetStep(3),
	})
}

// shoveAsideNotStartingPlayer is "you aren't the starting player".
func shoveAsideNotStartingPlayer(g *game.Game, you uuid.UUID) bool {
	if g.StartingSeat < 0 || g.StartingSeat >= len(g.Seats) {
		return true
	}
	return g.Seats[g.StartingSeat].ID != you
}
