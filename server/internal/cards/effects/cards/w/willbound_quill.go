package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Willbound Quill — Artifact {4} (Alchemy: Reality Fracture, yfra; S82 GAP7
// batch f193, #6479):
//
//	"{T}: Add one mana of any color.
//	 Actualize — Whenever you cast a spell that isn't from your starting
//	 deck, copy that spell. You may choose new targets for the copy."
//
// Actualize is S7-16's Actualize (S7-06's provenance). The copy is Double
// Vision's: made under the trigger's controller from last-known information
// if the spell has already left the stack (CR 608.2h), with new targets the
// controller may choose (CR 707.10c). The copy is created, not cast, so it
// does not trigger the Quill again.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d9451fb3-b846-4a19-815b-4f696a627e99",
		Name:         "Willbound Quill",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{W|U|B|R|G}",
			Label:    "{T}: Add one mana of any color",
		}},
		Triggered: []game.TriggeredAbility{
			effects.Actualize("Willbound Quill — copy that spell; you may choose new targets for the copy",
				effects.CopyTheTriggeringSpellWithNewTargets),
		},
	})
}
