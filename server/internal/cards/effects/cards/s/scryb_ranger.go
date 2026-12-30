package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Scryb Ranger — Creature — Faerie Ranger {1}{G}, 1/1 (Time Spiral, #5596):
//
//	"Flash
//	 Flying, protection from blue
//	 Return a Forest you control to its owner's hand: Untap target creature.
//	 Activate only once each turn."
//
// Quirion Ranger's ability: the return-to-hand cost and the per-object
// activations-this-turn count (an ACTIVATION count, so two on the stack cannot
// both be announced, and a Ranger that died and came back has a fresh use,
// CR 400.7). Flash, flying and protection from blue are the keywords.
//
// No simplification.
func init() {
	const label = "Return a Forest you control to its owner's hand: Untap target creature. Activate only once each turn."
	effects.Register(effects.Spec{
		OracleID:        "d1961110-575b-4a1b-9cee-db0e1f0fdbc1",
		Name:            "Scryb Ranger",
		Purpose:         game.Purpose{Answers: game.AnswerCombatGrant | game.AnswerMakesBlocker},
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash", "flying", game.ProtectionFromColor("U")},
		Activated: []effects.ActivatedAbility{{
			Label:     label,
			Cost:      effects.ReturnAPermanentToHand("a Forest you control", effects.HasSubtype("Forest")),
			Condition: effects.OncePerTurnActivation(label),
			Targets:   effects.Beneficial(effects.TargetCreature("target creature")),
			Effect:    effects.UntapTheTarget,
		}},
	})
}
