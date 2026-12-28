package cardsr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Recon Craft Theta — Artifact — Vehicle {4}, 4/4 (Fallout, #5948):
//
//	"Flying
//	 When this Vehicle enters, create a 0/0 blue Alien creature token. Put a
//	 +1/+1 counter on it.
//	 Whenever this Vehicle attacks, proliferate.
//	 Crew 2"
//
// The Alien is created and then given its counter in the same resolution,
// to the token once it has entered (a 0/0 that is not given the counter
// dies as a state-based action). The counter is not put on a token a
// replacement kept off the battlefield.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "8fba247e-9849-4a06-84ff-242894b0503a",
		Name:            "Recon Craft Theta",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Recon Craft Theta — create a 0/0 blue Alien creature token and put a +1/+1 counter on it",
				effects.Do(effects.Instruction(func(ctx *effects.Context) error {
					return effects.CreateToken{
						Template: effects.TokenCard("0/0 blue Alien"), N: 1,
						Then: effects.WithTheTokens{Card: "Recon Craft Theta", Counters: 1}.Then(ctx, uuid.Nil),
					}.Apply(ctx)
				}))),
			effects.WheneverThisAttacks("Recon Craft Theta — proliferate", effects.Do(effects.Proliferate{})),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "Crew 2",
			Cost:    effects.CrewCost(2),
			Purpose: game.Purpose{Answers: game.AnswerAnimate},
			Effect:  effects.CrewEffect("Recon Craft Theta"),
		}},
	})
}
