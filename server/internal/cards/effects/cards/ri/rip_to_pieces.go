package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Rip to Pieces — Sorcery, no mana cost (Xenagos boss deck, tdag, #6479):
//
//	"At the beginning of combat this turn, each Reveler deals 1 damage to each
//	 player and each creature those players control."
//
// A delayed trigger with the stated duration "this turn" (CR 603.7b), firing at
// the beginning of each combat this turn. Every Reveler deals its own damage
// (each is a separate source) in one simultaneous event; "those players" is
// every player, so every creature is hit.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f6ffb133-cecd-4dd1-848c-5956f5bef70d",
		Name:         "Rip to Pieces",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, Amount: 1, Partial: true}},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.ScheduleDelayedTrigger{
				At:           game.StepBeginCombat,
				Label:        "Rip to Pieces — each Reveler deals 1 damage to each player and each creature",
				EachThisTurn: true,
				Body:         effects.S82OldE006RipToPieces,
			}.Apply(ctx)
		},
	})
}
