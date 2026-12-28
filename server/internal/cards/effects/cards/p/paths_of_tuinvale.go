package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Paths of Tuinvale — Instant {1}{U} (Alchemy: Wilds of Eldraine, S82 GAP7
// f132, #6479):
//
//	"Choose one or both —
//	 • Return target creature you control to its owner's hand. That card
//	   perpetually gains 'This spell costs {1} less to cast.'
//	 • Return target creature you don't control to its owner's hand. That
//	   card perpetually gains 'This spell costs {1} more to cast.'"
//
// Each bullet bounces its target and, only if the card reached a hand (the
// bounce's own tail, CR 400.7), gives that card a perpetual granted ability
// (S7-04): a bundle this card registers whose one self cost modifier prices
// the card wherever it is cast from, as game.SelfCostModifiersFor reads it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "02600fd0-8538-4d38-aa9f-60b211366653",
		Name:         "Paths of Tuinvale",
		Purpose:      game.Purpose{Answers: game.AnswerSurvive | game.AnswerRemove},
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{
			effects.Gap7SpellCostGrant(pathsOfTuinvaleLessKey, 1, true),
			effects.Gap7SpellCostGrant(pathsOfTuinvaleMoreKey, 1, false),
		},
		Modes: effects.ChooseN("Choose one or both", 1, 2,
			effects.ModeDoing("Return target creature you control to its owner's hand. That card perpetually gains \"This spell costs {1} less to cast.\"",
				effects.TargetCreature("target creature you control", effects.YouControl()),
				pathsOfTuinvaleBounce(pathsOfTuinvaleLessTail)),
			effects.ModeWithPurpose(effects.ModeDoing("Return target creature you don't control to its owner's hand. That card perpetually gains \"This spell costs {1} more to cast.\"",
				effects.TargetCreature("target creature you don't control", effects.YouDontControl()),
				pathsOfTuinvaleBounce(pathsOfTuinvaleMoreTail)), game.Purpose{RemovesByBounce: true}),
		),
	})
}

const (
	pathsOfTuinvaleLessKey = "paths-of-tuinvale/costs-one-less"
	pathsOfTuinvaleMoreKey = "paths-of-tuinvale/costs-one-more"
)

// pathsOfTuinvaleLessTail and pathsOfTuinvaleMoreTail give the bounced card
// its bundle. On-disk keys: never renamed, never reused.
var pathsOfTuinvaleLessTail = effects.Gap7GrantToBouncedTail("tail/gap7-f132-paths-of-tuinvale-less", pathsOfTuinvaleLessKey)
var pathsOfTuinvaleMoreTail = effects.Gap7GrantToBouncedTail("tail/gap7-f132-paths-of-tuinvale-more", pathsOfTuinvaleMoreKey)

// pathsOfTuinvaleBounce is one bullet: bounce the bullet's target, then the
// tail.
func pathsOfTuinvaleBounce(tail game.TailRef) func(*game.StackItem, *effects.Context, int) error {
	return func(_ *game.StackItem, ctx *effects.Context, occ int) error {
		t, ok := effects.ModeTarget(ctx, occ)
		if !ok || t.Kind != game.TargetCard {
			return nil
		}
		return effects.BounceToHand{Target: t.ID, ThenTail: game.KeyedTail{Ref: tail, Player: ctx.Controller(), Source: ctx.Source()}}.Apply(ctx)
	}
}
