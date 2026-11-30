package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Hyperion Blacksmith — Creature — Human Artificer {1}{R}{R}, 2/2 (Legends,
// S82 OLD b866, #5639):
//
//	"{T}: You may tap or untap target artifact an opponent controls."
//
// Mind Over Matter's tap-or-untap on a narrower target. "You may" is covered
// by the choice itself: tapping a tapped permanent and untapping an untapped
// one do nothing. A tap ability, so summoning sickness applies.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "bafad165-c2aa-45d1-8f99-05e752450dfd",
		Name:         "Hyperion Blacksmith",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: You may tap or untap target artifact an opponent controls.",
			Purpose: game.Purpose{Answers: game.AnswerRestrict},
			Cost:    effects.TapCost(),
			Targets: effects.TargetPermanent("target artifact an opponent controls", effects.Artifact(), effects.OpponentControls()),
			Effect:  effects.B38TapOrUntapTarget("Hyperion Blacksmith"),
		}},
	})
}
