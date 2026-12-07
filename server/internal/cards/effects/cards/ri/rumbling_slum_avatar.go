package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Rumbling Slum Avatar — Vanguard (MTGO Vanguard, hand +1, life +1):
//
//	"At the beginning of your upkeep, Rumbling Slum Avatar deals 1 damage to
//	 each opponent."
//
// A trigger of a vanguard, working from its owner's command zone (CR 902.7,
// ADR 0232), on its owner's upkeep only. The vanguard is the source of the
// damage, which is dealt to all opponents at once (CR 120.2); it is not combat
// damage. No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7a56659d-51ad-4f01-a4f9-1bd5f76f364c",
		Name:         "Rumbling Slum Avatar",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Rumbling Slum Avatar — deals 1 damage to each opponent",
				effects.Do(effects.DamageEachOpponent{N: 1})),
		},
	})
}
