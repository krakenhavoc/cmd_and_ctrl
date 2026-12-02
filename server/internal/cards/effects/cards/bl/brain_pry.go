package cardsbl

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Brain Pry — Sorcery {1}{B} (Dissension, S82 OLD gap d070, #5598):
//
//	"Choose a nonland card name. Target player reveals their hand. That player
//	 discards a card with that name. If they can't, you draw a card."
//
// The caster names a nonland card on resolution (Cabal Therapy's keyed name
// choice), the hand is revealed and, if it holds a nonland card with that name,
// one of them is discarded (copies are identical, so which one is moot); with
// none, the caster draws a card. A target that is no longer legal makes the
// whole spell do nothing (CR 608.2b), so no name is asked for.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "94dc9937-91e3-4c38-a544-c1cdb6989222",
		Name:         "Brain Pry",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target player"),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			victim := effects.FirstLegalTargetPlayer(ctx)
			if victim == uuid.Nil {
				return nil
			}
			ctx.Game.QueueCardNameChoiceKeyedForEffect(ctx.Controller(), ctx.Source(),
				"Brain Pry — choose a nonland card name",
				effects.WithCarry(ctx.ItemTail(brainPryNamed), victim))
			return nil
		},
	})
}

var brainPryNamed = effects.CardTail("then/s82-old-d070-brain-pry-named", func(ctx *effects.Context, o game.TailOutcome) error {
	victim := effects.TailCarry0(o)
	p := ctx.Game.PlayerByIDForEffect(victim)
	if p == nil {
		return nil
	}
	ctx.Game.RevealHandForEffect(victim)
	for _, c := range p.Hand.Cards {
		if !c.IsLand() && game.CardNameMatches(c, o.Tail.Word) {
			return ctx.Game.DiscardCardsKeyedForEffect(victim, []uuid.UUID{c.InstanceID}, ctx.Source(), game.KeyedTail{})
		}
	}
	return effects.DrawCards{Player: ctx.Controller(), N: 1}.Apply(ctx)
})
