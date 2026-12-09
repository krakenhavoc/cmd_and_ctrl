package cardsso

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Spin into Myth — Instant {4}{U} (Archenemy, #5580):
//
//	"Put target creature on top of its owner's library, then fateseal 2.
//	 (To fateseal 2, look at the top two cards of an opponent's library, then
//	 put any number of them on the bottom of that library and the rest on top
//	 in any order.)"
//
// The tuck is Submerge's (a token put there ceases to exist, CR 111.8), and
// then its caster chooses an opponent and fateseals that opponent's library
// (CR 701.29a): Game.FatesealKeyedForEffect, scry's prompt over the chosen
// opponent's library, a look at the cards that only the caster sees. A spell
// whose only target is illegal on resolution does not resolve (CR 608.2b), so
// it neither tucks nor fateseals. Fateseal is not a scry, so "whenever you
// scry" does not see it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4a4cf6e2-8673-45b8-bc21-cd030f312cd1",
		Name:         "Spin into Myth",
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if err := effects.PutTargetOnTopOfOwnersLibrary(item, ctx); err != nil {
				return err
			}
			return effects.ChoosePlayer{
				Among:    effects.Opponents,
				Question: "Spin into Myth — choose an opponent to fateseal 2",
				ThenKey:  spinIntoMythFateseal,
			}.Apply(ctx)
		},
	})
}

// spinIntoMythFateseal is the rest of the spell once the opponent is named:
// fateseal 2 on their library. An on-disk key: never renamed, never reused.
var spinIntoMythFateseal = effects.ChoosePlayerThen("option-pick/s82-old-c021-spin-into-myth-fateseal",
	func(ctx *effects.Context, chosen uuid.UUID, _ []uuid.UUID) error {
		if chosen == uuid.Nil {
			return nil
		}
		ctx.Game.FatesealKeyedForEffect(ctx.Controller(), chosen, ctx.Source(), 2, game.KeyedTail{})
		return nil
	})
