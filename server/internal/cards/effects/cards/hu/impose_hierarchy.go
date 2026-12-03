package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Impose Hierarchy — Instant {1}{B} (Alchemy: Secrets of Strixhaven, S82 GAP7
// f100, #6479):
//
//	"Destroy target creature with mana value 4 or less. You gain 1 life for
//	 each creature card in its controller's hand."
//
// The creature's controller is read before it is destroyed (CR 608.2h: a
// destroyed creature's last-known controller), and the hand is counted as the
// spell resolves, so a creature card the destroyed creature's controller holds
// counts whether or not the destruction happened (a regenerated or indestructible
// creature still counts); if the target is illegal on resolution the whole
// spell does nothing (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "36215513-1c21-415f-b3bd-fb2eac14895b",
		Name:         "Impose Hierarchy",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Targets:      effects.TargetCreature("target creature with mana value 4 or less", effects.ManaValueLE(4)),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			id, ok := effects.B16FirstLegalTargetCard(ctx)
			if !ok {
				return nil
			}
			c, found := ctx.Game.LookupCardForEffect(id)
			if !found {
				return nil
			}
			p := ctx.Game.PlayerByIDForEffect(c.Controller)
			if err := (effects.DestroyTarget{Target: id}).Apply(ctx); err != nil {
				return err
			}
			if p == nil {
				return nil
			}
			n := 0
			for _, h := range p.Hand.Cards {
				if h.IsCreature() {
					n++
				}
			}
			return effects.GainLife{Amount: n}.Apply(ctx)
		},
	})
}
