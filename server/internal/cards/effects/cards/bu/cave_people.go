package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Cave People — Creature — Human {1}{R}{R}, 1/4 (The Dark, S82 OLD b859, #5638):
//
//	"Whenever this creature attacks, it gets +1/-2 until end of turn.
//	 {1}{R}{R}, {T}: Target creature gains mountainwalk until end of turn."
//
// The attack trigger shrinks its toughness as well as raising its power, to 2/2 for the turn. The second
// row taps, so summoning sickness applies (CR 302.6), and may target any creature.
//
// No simplification.
func init() {
	const label = "Cave People — +1/-2 until end of turn"
	effects.Register(effects.Spec{
		OracleID:     "6a4e8d44-e6ee-40f7-8df4-52fa4cb346aa",
		Name:         "Cave People",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{effects.WheneverThisAttacks(label, effects.ThisGetsUntilEndOfTurn(1, -2, label))},
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{R}{R}, {T}: Target creature gains mountainwalk until end of turn.",
			Purpose: effects.ForTargets(effects.BenefitUntilEOT(0, 0, 0, "mountainwalk")),
			Cost:    effects.Plus(effects.ManaCost("{1}{R}{R}"), effects.TapCost()),
			Targets: effects.TargetCreature("target creature"),
			Effect:  effects.NeoB07TargetGetsUntilEOT("Cave People — mountainwalk until end of turn", 0, 0, "mountainwalk"),
		}},
	})
}
