package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Teferi's Contingency — Instant {W}{U}{U} (Alchemy: Dominaria United, S82
// GAP7 f120, #6479):
//
//	"Counter target spell. Each card in its controller's graveyard, hand, and
//	 library with the same name as that spell perpetually gains "This spell
//	 costs {2} more to cast.""
//
// The spell's name and controller are read first (a countered spell is a card
// in a graveyard afterwards, and that card is one of the namesakes), then the
// counter, then each namesake in the controller's graveyard, hand and library
// gets the cost increase (S7-04, game/perpetual_cost.go). A spell that was
// already gone (an illegal target) does nothing at all (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ecf0f7f7-6940-4618-9a13-ca4ae09694e3",
		Name:         "Teferi's Contingency",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Targets:      effects.TargetSpell("target spell"),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if len(item.Targets) == 0 {
				return nil
			}
			spell, ok := ctx.Game.LookupCardForEffect(item.Targets[0].ID)
			if !ok {
				return nil
			}
			name, controller := spell.Name, spell.Controller
			if err := (effects.CounterTarget{StackID: item.Targets[0].ID}).Apply(ctx); err != nil {
				return err
			}
			for _, id := range effects.Gap7SameNameCardsInZonesOf(ctx.Game, controller, name) {
				if err := effects.PerpetuallyModifyCard(ctx, id, game.PerpetualCostMoreMod(2)); err != nil {
					return err
				}
			}
			return nil
		},
	})
}
