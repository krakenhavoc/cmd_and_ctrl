package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Thunder Totem — Artifact {3} (Time Spiral, #5596):
//
//	"{T}: Add {W}.
//	 {1}{W}{W}: This artifact becomes a 2/2 white Spirit artifact creature
//	 with flying and first strike until end of turn."
//
// Chronatog Totem's animation (S82OldD101TotemAnimate).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "89560e1c-b7fb-46b7-955e-647e3ae9091b",
		Name:         "Thunder Totem",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{W}",
			Label:    "Add {W}",
		}},
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{W}{W}: This artifact becomes a 2/2 white Spirit artifact creature with flying and first strike until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerAnimate, EmptyWhen: game.EmptyWithoutCombat},
			Cost:    effects.ManaCost("{1}{W}{W}"),
			Effect:  effects.S82OldD101TotemAnimate("Thunder Totem", 2, 2, "W", "Spirit", "flying", "first strike"),
		}},
	})
}
