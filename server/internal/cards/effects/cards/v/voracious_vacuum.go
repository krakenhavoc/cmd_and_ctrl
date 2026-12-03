package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Voracious Vacuum — Host Artifact Creature — Construct {3}, 1/1 (Unstable,
// #6479 f155):
//
//	"When this creature enters, put a +1/+1 counter on target creature."
//
// A host (S7-09, game/augment.go): the enters trigger is its host ability.
// The target is chosen as the trigger goes on the stack and re-checked as it
// resolves (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ecd567aa-cbf0-4fc2-872c-a5c08ba60f52",
		Name:         "Voracious Vacuum",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.HostETB(effects.Targeting(effects.WhenThisEnters("Voracious Vacuum — put a +1/+1 counter on target creature",
				func(g *game.Game, item *game.StackItem) error {
					return effects.PutPlusOneCounterOnTheTarget(effects.NewContext(g, item))
				}),
				effects.TargetCreature("target creature"))),
		},
	})
}
