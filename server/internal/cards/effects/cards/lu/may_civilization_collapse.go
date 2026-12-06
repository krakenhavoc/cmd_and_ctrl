package cardslu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// May Civilization Collapse — Scheme (Archenemy: Nicol Bolas, GAP7 batch f220,
// seam S7-19, #6479):
//
//	"When you set this scheme in motion, target opponent chooses self or others.
//	 If that player chooses self, that player sacrifices two lands of their
//	 choice. If the player chooses others, each of your other opponents
//	 sacrifices a land of their choice."
//
// Feed the Machine's shape with lands: the opponent is targeted as the ability
// goes on the stack and, as it resolves, they (not the archenemy) choose "self"
// or "others". On "self" they sacrifice two lands of their choice (or the one
// they have); on "others" each of the archenemy's other opponents, in APNAP
// order, sacrifices a land of their choice, the target excluded. The choices are
// not targets. If the target became illegal the ability does not resolve (CR
// 608.2b).
//
// No simplification.
func init() {
	trigger := effects.WhenYouSetThisSchemeInMotion(mayCivilizationName+" — target opponent chooses self or others; self sacrifices two lands, others each sacrifice a land",
		func(g *game.Game, item *game.StackItem) error {
			ctx := effects.NewContext(g, item)
			target := effects.TargetedPlayerOf(ctx)
			if target == uuid.Nil {
				return nil
			}
			return effects.PickOption{
				Player:   target,
				Question: mayCivilizationName + " — choose self or others",
				Options: []game.ChoiceOption{
					{Label: "Self: you sacrifice two lands of your choice"},
					{Label: "Others: each of the archenemy's other opponents sacrifices a land of their choice"},
				},
				ThenKey:  mayCivilizationChosen,
				Carry:    []uuid.UUID{target},
				WithItem: true,
			}.Apply(ctx)
		})
	trigger.Targets = effects.TargetPlayer("target opponent", effects.Opponent())
	effects.Register(effects.Spec{
		OracleID:     "95342732-9c85-42a5-9063-539f26cf85c2",
		Name:         mayCivilizationName,
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Triggered:    []game.TriggeredAbility{trigger},
	})
}

const mayCivilizationName = "May Civilization Collapse"

// mayCivilizationChosen is the target opponent's answer: index 0 is self, 1 is
// others. An on-disk key: never renamed, never reused.
var mayCivilizationChosen = effects.OptionPickThen("option-pick/may-civilization-collapse-self-or-others",
	func(ctx *effects.Context, r game.OptionPicked) error {
		if len(r.Carry) == 0 {
			return nil
		}
		target := r.Carry[0]
		g := ctx.Game
		switch r.Index {
		case 0:
			return effects.F219PlayersSacrificeN(g, ctx.Item, []uuid.UUID{target}, 2, "a land", effects.Land(), mayCivilizationName+" — choose two lands to sacrifice")
		case 1:
			return effects.F219PlayersSacrificeN(g, ctx.Item, effects.F219OtherOpponents(g, ctx.Controller(), target), 1, "a land", effects.Land(), mayCivilizationName+" — choose a land to sacrifice")
		}
		return nil
	})
