package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

const steelingStanceForecast = "Forecast — {W}, Reveal this card from your hand: Target creature gets +1/+1 until end of turn."

// Steeling Stance — Instant {1}{W}{W} (Dissension, S82 gap batch d075, #5598):
//
//	"Creatures you control get +1/+1 until end of turn.
//	 Forecast — {W}, Reveal this card from your hand: Target creature gets
//	 +1/+1 until end of turn. (Activate only during your upkeep and only once
//	 each turn.)"
//
// The spell is Overrun's mass grant over the creatures you control as it
// resolves (CR 611.2c), so one that enters later is untouched. Forecast
// (CR 702.57a) works from the hand (Piercing Rays's shape) and pumps one target
// creature.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c454d5af-5617-4ddf-a9be-dd7d154b55ad",
		Name:         "Steeling Stance",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerPump},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.BoostUntilEOT{Match: effects.And(effects.Creature(), effects.YouControl()), Power: 1, Toughness: 1, Label: "Steeling Stance — +1/+1 until end of turn"}.Apply(ctx)
		},
		Activated: []effects.ActivatedAbility{{
			Label:     steelingStanceForecast,
			Purpose:   effects.ForTargets(effects.BenefitUntilEOT(0, 1, 1)),
			Zones:     []game.ZoneKind{game.ZoneHand},
			Cost:      effects.Plus(effects.ManaCost("{W}"), game.AbilityCost{RevealThis: true}),
			Targets:   effects.TargetCreature("target creature"),
			Condition: effects.AllConditions(effects.DuringYourUpkeep(), effects.OncePerTurnActivation(steelingStanceForecast)),
			Effect:    effects.BoostTargetUntilEOT("Steeling Stance — +1/+1", 1, 1),
		}},
	})
}
