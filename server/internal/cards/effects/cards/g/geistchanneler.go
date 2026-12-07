package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Geistchanneler — Creature — Human Wizard {1}{U}, 1/3 (Alchemy: Innistrad,
// S82 GAP8 g005, #6479):
//
//	"When this creature enters, choose an instant or sorcery card in your
//	 hand with mana value 3 or greater. It perpetually gains "This spell
//	 costs {2} less to cast.""
//
// A choice, not a target, made as the trigger resolves and hidden from the
// table; with no such card nothing is asked. The reduction is S7-04's
// perpetual cost change.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "192e6f26-242e-4ae5-b9df-532044c9e92b",
		Name:         "Geistchanneler",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Geistchanneler — choose an instant or sorcery card in your hand with mana value 3 or greater; it perpetually gains \"This spell costs {2} less to cast.\"",
				effects.Gap7ChooseInHand("choose-cards/geistchanneler-cost",
					"Geistchanneler — choose an instant or sorcery card in your hand with mana value 3 or greater",
					func(c game.Card) bool { return (c.IsInstant() || c.IsSorcery()) && c.ManaValue() >= 3 },
					effects.Gap7PerpetualMods("Geistchanneler", game.PerpetualCostLessMod(2)))),
		},
	})
}
