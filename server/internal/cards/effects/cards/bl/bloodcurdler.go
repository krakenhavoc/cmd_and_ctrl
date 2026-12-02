package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Bloodcurdler — Creature — Horror {1}{B}, 1/1 (Odyssey, S82 gap batch d011, #5613):
//
//	"Flying
//	 At the beginning of your upkeep, mill a card.
//	 Threshold — As long as there are seven or more cards in your graveyard, this
//	 creature gets +1/+1 and has \"At the beginning of your end step, exile two
//	 cards from your graveyard.\""
//
// The size bonus is a threshold self-modifier (FraThresholdSelfPT); the granted
// end-step trigger is a layer 6 grant on itself under the same condition, its
// two exiles chosen by its controller.
//
// No simplification.
func init() {
	grant, static := effects.OldD011BloodcurdlerGrant()
	effects.Register(effects.Spec{
		OracleID:        "3f53fd3e-9116-4599-81df-a9390461b549",
		Name:            "Bloodcurdler",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Bloodcurdler — mill a card", effects.Do(effects.MillCards{N: 1})),
		},
		Static: []game.StaticAbility{effects.FraThresholdSelfPT(1, 1), static},
		Grants: []effects.AbilityGrant{grant},
	})
}
