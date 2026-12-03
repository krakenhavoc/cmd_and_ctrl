package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Spotlight Falcon — Artifact Creature — Bird {2}{W}{W}, 4/3 (Alchemy):
//
//	"As an additional cost to cast this spell, you may collect evidence 5.
//	 Flying
//	 When Spotlight Falcon enters, if evidence was collected, conjure a
//	 card named Spotlight Falcon into your hand."
//
// The optional cost is collect evidence 5 (CR 701.59). The enter trigger is
// Crimestopper Sprite's: the answer is read off the permanent as the trigger
// goes on the stack and re-read as it resolves (CR 603.4). The conjured
// Falcon is a real card (ADR 0099 amendment 2026-11-24).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "da42a37f-a930-4139-8dc2-2516308b1cad",
		Name:            "Spotlight Falcon",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		OptionalCosts:   []game.AdditionalCost{effects.OptionalCollectEvidence(5)},
		Triggered: []game.TriggeredAbility{effects.WhenThisEntersEvidence(
			"Spotlight Falcon — if evidence was collected, conjure a card named Spotlight Falcon into your hand",
			func(g *game.Game, item *game.StackItem) error {
				if !effects.ItemEvidenceCollected(item) {
					return nil
				}
				return spotlightFalconConjure.Apply(effects.NewContext(g, item))
			})},
	})
}

var spotlightFalconConjure = effects.CheckConjure("Spotlight Falcon",
	effects.Conjure{Names: []string{"Spotlight Falcon"}, Zone: game.ZoneHand})
