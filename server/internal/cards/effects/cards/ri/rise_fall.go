package cardsri

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Rise // Fall — split card {U}{B} // {B}{R} (Dissension, S82 gap batch d074,
// #5598):
//
//	Rise (Sorcery): "Return target creature card from a graveyard and target
//	 creature on the battlefield to their owners' hands."
//	Fall (Sorcery): "Target player reveals two cards at random from their
//	 hand, then discards each nonland card revealed this way."
//
// Rise's two clauses are each judged on their own (CR 608.2b): a creature card
// that has gone does not stop the bounce of the creature, and vice versa; both
// go to their owners' hands. Fall picks two cards at random on the keyed random
// stream (a hand of one reveals that one, an empty hand nothing), reveals them
// to the table, and the target discards each nonland one of those, all at once
// and not by their choice; the lands stay in the hand.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "814f06aa-b48e-4c7f-b4cd-595d89176d0e",
		Name:         "Rise",
		Completeness: effects.CompletenessFull,
		Targets: effects.Clauses(
			effects.TargetCardInGraveyard("target creature card from a graveyard", effects.Creature()),
			effects.TargetCreature("target creature on the battlefield"),
		),
		OnResolve: effects.ResolveSteps(
			effects.Instruction(effects.ReturnTheFirstClausesCardToHand),
			effects.Instruction(func(ctx *effects.Context) error {
				t, ok := ctx.ClauseTarget(1)
				if !ok || t.Kind != game.TargetCard {
					return nil
				}
				return effects.BounceToHand{Target: t.ID}.Apply(ctx)
			}),
		),
	})
	effects.Register(effects.Spec{
		OracleID:     "814f06aa-b48e-4c7f-b4cd-595d89176d0e#1",
		Name:         "Fall",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target player"),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			victim, hasVictim := effects.FirstLegalPlayerTarget(ctx)
			if !hasVictim {
				return nil
			}
			p := ctx.Game.PlayerByIDForEffect(victim)
			if p == nil || p.Hand == nil || p.Hand.Size() == 0 {
				return nil
			}
			ids := make([]uuid.UUID, 0, p.Hand.Size())
			for _, c := range p.Hand.Cards {
				ids = append(ids, c.InstanceID)
			}
			picked := ctx.Game.ChooseAtRandomForEffect(effects.RandomDraw(ctx), ids, 2)
			if len(picked) == 0 {
				return nil
			}
			ctx.Game.RevealForEffect(game.RevealSpec{Player: victim, Source: ctx.Source(), Cards: picked, Reason: "Fall"})
			var discard []uuid.UUID
			for _, id := range picked {
				if c, found := ctx.Game.LookupCardForEffect(id); found && !c.IsLand() {
					discard = append(discard, id)
				}
			}
			if len(discard) == 0 {
				return nil
			}
			return ctx.Game.DiscardCardsKeyedForEffect(victim, discard, ctx.Source(), game.KeyedTail{})
		},
	})
}
