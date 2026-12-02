package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Gravestorm — Enchantment {B}{B}{B} (Odyssey, S82 gap batch d014, #5613):
//
//	"At the beginning of your upkeep, target opponent may exile a card from
//	 their graveyard. If that player doesn't, you may draw a card."
//
// The opponent is chosen as the trigger goes on the stack. As it resolves that
// opponent is offered their graveyard (Web of Inertia's pick); exiling one is
// "does", and picking none, or having no card to pick, is "doesn't", which
// asks the Gravestorm's controller whether to draw. A target that has become
// illegal does nothing (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c815d510-73c9-4a8b-9947-f478a2f5297d",
		Name:         "Gravestorm",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.AtYourUpkeep("Gravestorm — target opponent may exile a card from their graveyard; if they don't, you may draw a card",
				effects.OldD014TheyExileOrYouMayDraw), effects.TargetPlayer("target opponent", effects.Opponent())),
		},
	})
}
