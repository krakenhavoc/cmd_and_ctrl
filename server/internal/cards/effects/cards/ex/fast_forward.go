package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Fast Forward — {4}{R} Sorcery (Teenage Mutant Ninja Turtles Commander,
// #5011):
//
//	"This spell costs {1} less to cast for each opponent you attacked
//	 this turn.
//	 Goad all creatures your opponents control. (Until your next turn,
//	 those creatures attack each combat if able and attack a player
//	 other than you if able.)"
//
// The reduction counts the opponents a creature of yours was declared
// attacking this turn (CR 601.2f; it touches the generic part only, so
// three opponents make it {1}{R}). An attack on a planeswalker or battle
// is not an attack on that player. The goad is Disrupt Decorum's, on
// every creature an opponent controls as it resolves (CR 701.15).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c92f78c4-c8ec-4bdb-85f4-3a206b709f0f",
		Name:         "Fast Forward",
		Completeness: effects.CompletenessFull,
		// #7154: the bot prices the attacks the goad turns away.
		Purpose: game.Purpose{GoadsOpponents: true},
		SelfCostModifiers: []game.CostModifier{
			effects.CostsLessEach(func(q game.CostQuery) int {
				if q.Game == nil {
					return 0
				}
				return effects.OpponentsYouAttackedThisTurn(q.Game, q.Controller)
			}, "This spell costs {1} less to cast for each opponent you attacked this turn."),
		},
		OnResolve: effects.GoadAllCreaturesYourOpponentsControl,
	})
}
