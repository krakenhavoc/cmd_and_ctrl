package cardsex

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Festival — Instant {W} (The Dark, S82 OLD b863, #5638):
//
//	"Cast this spell only during an opponent's upkeep.
//	 Creatures can't attack this turn."
//
// The cast gate is Mirror Match's, reading the step and whose turn it is: the
// upkeep of a player other than the caster. The effect is Orim's Chant's
// kicked half: a scoped rule effect (CR 611.2c) on every creature, until end of
// turn, that adds "can't attack" (CR 508.1c), so it covers creatures that
// arrive later this turn as well and the declare attackers step that follows.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8e594801-4a8d-4dcd-b328-7eb3de65cf90",
		Name:         "Festival",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRestrict},
		CastCondition: func(g *game.Game, caster uuid.UUID, _ game.Card) bool {
			return g.Turn.Step == game.StepUpkeep && effects.GapB127IsOpponentsTurn(g, caster)
		},
		CastConditionLabel: "Cast this spell only during an opponent's upkeep.",
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			ctx.Game.RegisterScopedRuleEffectForEffect(ctx.Source(), game.ScopeCreatures, ctx.Controller(),
				[]game.Mod{game.AddRestrictionsMod(game.CantAttack)}, effects.DurationUntilEndOfTurn(ctx),
				"Festival — creatures can't attack this turn")
			return nil
		},
	})
}
