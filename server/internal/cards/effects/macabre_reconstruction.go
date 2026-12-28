package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Macabre Reconstruction — Sorcery {3}{B} (Murders at Karlov Manor,
// #4469):
//
//	"This spell costs {2} less to cast if a creature card was put into
//	 your graveyard from anywhere this turn.
//	 Return up to two target creature cards from your graveyard to your
//	 hand."
//
// The discount is a self cost modifier read off the turn's tally
// (Game.CreatureCardsToGraveyardThisTurn): a creature card you own arriving
// in your graveyard from any other zone. A token is not a card, so a creature
// token dying does not count. The return is Does Machines' "up to two
// target … cards from your graveyard".
//
// No simplification.
func init() {
	Register(Spec{
		OracleID:     "04633ecd-eac0-426a-83a5-8e88262fca30",
		Name:         "Macabre Reconstruction",
		Purpose:      game.Purpose{EmptyWhen: game.EmptyWithoutTargets},
		Completeness: CompletenessFull,
		Targets:      TargetCardInGraveyard("up to two target creature cards from your graveyard", Creature(), YouOwn()).WithCount(0, 2),
		SelfCostModifiers: []game.CostModifier{
			CostsLess(2, "This spell costs {2} less to cast if a creature card was put into your graveyard from anywhere this turn.",
				func(q game.CostQuery) bool {
					return q.Game != nil && CreatureCardPutIntoYourGraveyardThisTurn(q.Game, q.Controller)
				}),
		},
		OnResolve: func(_ *game.StackItem, ctx *Context) error {
			return ReturnLegalGraveyardTargetsToHand(ctx)
		},
	})
}

// creatureCardPutIntoYourGraveyardThisTurn is "a creature card was put
// into your graveyard from anywhere this turn". The turn's tally judged
// each card as it arrived, so one that has since left the graveyard, or
// come back as something else (Enduring Curiosity), still counts.
//
// Caller holds g.mu.
func CreatureCardPutIntoYourGraveyardThisTurn(g *game.Game, player uuid.UUID) bool {
	return g.CreatureCardsToGraveyardThisTurn(player) > 0
}
