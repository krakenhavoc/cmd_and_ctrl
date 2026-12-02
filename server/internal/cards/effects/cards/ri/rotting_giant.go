package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Rotting Giant — Creature — Zombie Giant {1}{B}, 3/3 (Odyssey, S82 gap batch
// d020, #5613):
//
//	"Whenever this creature attacks or blocks, sacrifice it unless you exile a
//	 card from your graveyard."
//
// One trigger on either event. "Unless you exile" is a payment you may make as
// it resolves (CR 118.12a); a player with an empty graveyard cannot and so
// sacrifices it.
func init() {
	const label = "Rotting Giant — sacrifice it unless you exile a card from your graveyard"
	effects.Register(effects.Spec{
		OracleID:     "09bf80cc-1112-4f4c-9431-92d741bf2230",
		Name:         "Rotting Giant",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.OnAny([]game.EventKind{game.EventAttack, game.EventBlock}, effects.ThisAttacksOrBlocks, label,
				effects.OldD020SacrificeUnlessExileFromGraveyard(label)),
		},
	})
}
