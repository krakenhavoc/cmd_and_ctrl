package cardsco

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Confront the Assault — Instant {4}{W} (Arena Beta, S82 gap7 f083, #6479):
//
//	"Cast this spell only if a creature is attacking you.
//	 Create three 1/1 white Spirit creature tokens with flying."
//
// The restriction is a CastCondition, judged once as the spell is cast
// (CR 601.2): a creature attacking you yourself, not a planeswalker or battle
// you control. The tokens are the printed Spirits.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "beb3f812-da58-4f03-915b-dc473cd01554",
		Name:         "Confront the Assault",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 3, CreatureTokens: 3, Answers: game.AnswerMakesBlocker},
		CastCondition: func(g *game.Game, controller uuid.UUID, _ game.Card) bool {
			return effects.OldB515ACreatureIsAttackingYou(g, controller)
		},
		CastConditionLabel: "Cast this spell only if a creature is attacking you.",
		OnResolve:          effects.ResolveSteps(effects.CreateToken{Template: effects.TokenCard("1/1 white Spirit with flying"), N: 3}),
	})
}
