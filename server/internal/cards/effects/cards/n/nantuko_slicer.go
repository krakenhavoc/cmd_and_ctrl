package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Nantuko Slicer — Creature — Insect {2}{G}{G}, 3/2 (Alchemy: Dominaria;
// S82 GAP8 batch g061, seam S8-34, #6479):
//
//	"Kicker {B}
//	 When this creature enters, return target card from your graveyard to
//	 your hand. If this spell was kicked, conjure a duplicate of target
//	 card in an opponent's graveyard into your hand. It perpetually gains
//	 prismatic."
//
// The second target exists only when the creature was kicked: the clauses
// are read off the entering permanent's cast record (game.CardKickedTimes,
// Voyager Drake's TargetsFrom). Clause 0 returns a card of your graveyard
// to your hand; clause 1 is duplicated (S7-13) into your hand with
// prismatic (S8-34). Each clause that is illegal as the trigger resolves
// does nothing; the other still happens (CR 608.2b).
func init() {
	enters := effects.WhenThisEnters("Nantuko Slicer — return target card from your graveyard to your hand; if kicked, conjure a duplicate of target card in an opponent's graveyard",
		func(g *game.Game, item *game.StackItem) error {
			ctx := effects.NewContext(g, item)
			if t, ok := ctx.ClauseTarget(0); ok && t.Kind == game.TargetCard {
				if err := (effects.ReturnFromGraveyard{Target: t.ID, Dest: game.ZoneHand}).Apply(ctx); err != nil {
					return err
				}
			}
			if t, ok := ctx.ClauseTarget(1); ok && t.Kind == game.TargetCard {
				_, err := effects.ConjureDuplicatesWithPrismatic(ctx, ctx.Controller(), game.ZoneHand, t.ID)
				return err
			}
			return nil
		})
	enters.Purpose = effects.ForTargets(effects.ToHandTarget(1))
	enters.TargetsFrom = func(_ game.TriggerContext, source *game.Card, _ *game.Game) *game.TargetSpec {
		yours := effects.TargetCardInGraveyard("target card from your graveyard", effects.YouOwn())
		if game.CardKickedTimes(*source) <= 0 {
			return yours
		}
		return effects.Clauses(yours, effects.TargetCardInGraveyard("target card in an opponent's graveyard", effects.Not(effects.YouOwn())))
	}
	effects.Register(effects.Spec{
		OracleID:      "e6ea1ff2-0cfc-46cb-845c-06faf98cd388",
		Name:          "Nantuko Slicer",
		Completeness:  effects.CompletenessFull,
		OptionalCosts: []game.AdditionalCost{effects.Kicker("{B}")},
		Triggered:     []game.TriggeredAbility{enters},
	})
}
