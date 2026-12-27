package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Parhelion II — Legendary Artifact — Vehicle, 5/5, for {6}{W}{W}:
//
//	"Flying, first strike, vigilance
//	 Whenever Parhelion II attacks, create two 4/4 white Angel
//	 creature tokens with flying and vigilance that are attacking.
//	 Crew 4"
//
// "That are attacking" is the card. The Angels are PUT onto the
// battlefield attacking (CR 506.3c) rather than declared, so they
// fire no attack triggers — including Parhelion's own, which is what
// stops the ability making infinite Angels.
//
// Their controller chooses what each Angel attacks (CR 508.4). What
// Parhelion II attacked is asked about first, read off the EventAttack
// that fired the trigger, since Parhelion II may be gone by then.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "24d22bcb-8a77-4c47-a508-6f4bc093c1d0",
		Name:            "Parhelion II",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "first strike", "vigilance"},
		Activated: []effects.ActivatedAbility{{
			Label:   "Crew 4",
			Cost:    effects.CrewCost(4),
			Purpose: game.Purpose{Answers: game.AnswerAnimate},
			Effect:  effects.CrewEffect("Parhelion II"),
		}},
		Triggered: []game.TriggeredAbility{{
			Watches: []game.EventKind{game.EventAttack},
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return effects.AttackDeclared(ev, source)
			},
			Key: "Parhelion II — two attacking 4/4 Angels",
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.CreateTokensAttackingYourChoice{
					Template: effects.TokenCard("4/4 white Angel with flying and vigilance"),
					N:        2,
					Prefer:   effects.TriggerAttackTarget(item),
					Label:    "Parhelion II",
				}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}
