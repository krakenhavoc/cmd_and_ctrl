package cardse

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Electrostatic Blast — Instant {1}{R} (Alchemy: Innistrad, S82 GAP7 f097,
// #6479):
//
//	"Electrostatic Blast deals 2 damage to any target. You get a one-time
//	 boon with "When you cast an instant or sorcery spell, exile the top three
//	 cards of your library. You may play one of those cards until end of
//	 turn.""
//
// The boon's one trigger (EmblemSpec{Boon: true}) exiles the top three face up
// and opens ONE play permission over them (BudgetGroup, CastsLeft 1) that ends
// with the turn: playing any of the three, a land with the turn's land drop
// included, spends the use of all of them, and the rest stay exiled.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "794e1dcb-aa64-4824-8d7b-0c65fc3afa13",
		Name:         "Electrostatic Blast",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetAny(),
		Purpose:      effects.WithAnswers(effects.ForTargets(effects.DamageToTarget(0, 2)), game.AnswerRemove),
		OnResolve:    effects.ResolveSteps(effects.DamageTheClauseTarget(0, 2), effects.CreateEmblem{}),
		Emblem: &effects.EmblemSpec{
			Label: "Electrostatic Blast boon",
			Text:  "When you cast an instant or sorcery spell, exile the top three cards of your library. You may play one of those cards until end of turn.",
			Boon:  true,
			Triggered: []game.TriggeredAbility{
				effects.On(game.EventCast, effects.YouCast(effects.Or(effects.Instant(), effects.Sorcery())), "Electrostatic Blast boon — exile the top three cards of your library; you may play one of them until end of turn",
					func(g *game.Game, item *game.StackItem) error {
						perm := game.CastPermission{
							Player:      item.Controller,
							BudgetGroup: uuid.New(),
							CastsLeft:   1,
							Duration:    g.UntilEndOfTurnDuration(),
							Source:      item.SourceCardID,
							SourceName:  "Electrostatic Blast",
							Label:       "Electrostatic Blast boon — play one of the exiled cards until end of turn",
						}
						_, err := g.ExileTopWithPermissionForEffect(item.Controller, item.Controller, 3, perm)
						return err
					}),
			},
		},
	})
}
