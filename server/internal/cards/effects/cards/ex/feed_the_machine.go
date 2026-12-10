package cardsex

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Feed the Machine — Scheme (Archenemy: Nicol Bolas, GAP7 batch f219, seam
// S7-19, #6479):
//
//	"When you set this scheme in motion, target opponent chooses self or
//	 others. If that player chooses self, the player sacrifices two creatures
//	 of their choice. If the player chooses others, each of your other
//	 opponents sacrifices a creature of their choice."
//
// The opponent is targeted as the ability goes on the stack; as it resolves
// that opponent (not the archenemy) chooses "self" or "others" (a keyed option
// pick addressed to them). On "self" they sacrifice two creatures of their
// choice (or the one they have); on "others" each of the archenemy's other
// opponents, in APNAP order, sacrifices a creature of their choice, the target
// excluded. The choices are not targets. If the target became illegal the
// ability does not resolve (CR 608.2b).
//
// No simplification.
func init() {
	const name = "Feed the Machine"
	trigger := effects.WhenYouSetThisSchemeInMotion(name+" — target opponent chooses self or others; self sacrifices two creatures, others each sacrifice a creature",
		func(g *game.Game, item *game.StackItem) error {
			ctx := effects.NewContext(g, item)
			target := effects.TargetedPlayerOf(ctx)
			if target == uuid.Nil {
				return nil
			}
			return effects.PickOption{
				Player:   target,
				Question: name + " — choose self or others",
				Options: []game.ChoiceOption{
					{Label: "Self: you sacrifice two creatures of your choice"},
					{Label: "Others: each of the archenemy's other opponents sacrifices a creature of their choice"},
				},
				ThenKey:  feedTheMachineChosen,
				Carry:    []uuid.UUID{target},
				WithItem: true,
			}.Apply(ctx)
		})
	trigger.Targets = effects.TargetPlayer("target opponent", effects.Opponent())
	effects.Register(effects.Spec{
		OracleID:     "5abf733b-9b7e-463f-a918-07b5b3ccb49e",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Triggered:    []game.TriggeredAbility{trigger},
	})
}

// feedTheMachineChosen is the target opponent's answer: index 0 is self, 1 is
// others. An on-disk key: never renamed, never reused.
var feedTheMachineChosen = effects.OptionPickThen("option-pick/feed-the-machine-self-or-others",
	func(ctx *effects.Context, r game.OptionPicked) error {
		if len(r.Carry) == 0 {
			return nil
		}
		target := r.Carry[0]
		g := ctx.Game
		switch r.Index {
		case 0:
			return effects.F219PlayersSacrificeN(g, ctx.Item, []uuid.UUID{target}, 2, "a creature", effects.Creature(), name2+" — choose two creatures to sacrifice")
		case 1:
			return effects.F219PlayersSacrificeN(g, ctx.Item, effects.F219OtherOpponents(g, ctx.Controller(), target), 1, "a creature", effects.Creature(), name2+" — choose a creature to sacrifice")
		}
		return nil
	})

const name2 = "Feed the Machine"
