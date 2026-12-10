package cardsj

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Jalira's Showroom — Plane — Las Vegas (Unknown Event playtest, GAP7 seam S7-02;
// S82 GAP7 batch f196, #6479):
//
//	"Whenever you cast a creature spell, draw a card, then discard a card.
//	 Whenever chaos ensues, destroy up to one target creature. Its controller
//	 reveals cards from the top of their library until they reveal a creature card.
//	 That player puts that card onto the battlefield, then puts the rest on the
//	 bottom of their library in a random order."
//
// A plane (ADR 0216 slice 4); "you" is the planar controller. The cast trigger
// draws and then makes the controller discard a card of their choice (a real
// prompt). The chaos ability has an optional target; "its controller" is who
// controlled the creature when the ability began to resolve (CR 608.2h,
// read before the destroy, so a creature that dies is still its controller's
// to reveal for), and the rest is that player's own reveal: the run ends at the
// first creature card (a token never a hit, CR 108.2), that card enters under
// their control, and the rest of the run goes to the bottom of their library in
// a random order. A creature that was not destroyed (indestructible) still has
// its controller reveal. With no target nothing happens.
//
// No simplification.
func init() {
	cast := effects.WheneverYouCast(effects.Creature(), "Jalira's Showroom — draw a card, then discard a card",
		func(g *game.Game, item *game.StackItem) error {
			ctx := effects.NewContext(g, item)
			if err := (effects.DrawCards{N: 1}).Apply(ctx); err != nil {
				return err
			}
			return effects.DiscardOne(g, item, ctx.Controller())
		})
	chaos := effects.Targeting(
		effects.WheneverChaosEnsues("Jalira's Showroom — destroy up to one target creature; its controller reveals until a creature card, puts it onto the battlefield, and the rest on the bottom in a random order",
			func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				id := effects.FirstLegalBattlefieldTarget(ctx)
				if id == uuid.Nil {
					return nil
				}
				c, ok := g.LookupCardForEffect(id)
				if !ok {
					return nil
				}
				victim := c.Controller
				if err := (effects.DestroyTarget{Target: id}).Apply(ctx); err != nil {
					return err
				}
				return effects.RevealUntilThenPutOntoBattlefieldFor(ctx, victim, effects.Creature(), "Jalira's Showroom")
			}),
		effects.TargetCreature("up to one target creature").WithCount(0, 1))
	effects.Register(effects.Spec{
		OracleID:     "952ebec0-e983-4c1e-b677-d9748655ed6f",
		Name:         "Jalira's Showroom",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{cast, chaos},
	})
}
