package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Obscura Polymorphist — Creature — Octopus Wizard {1}{W}{U}, 2/2 (Alchemy:
// Streets of New Capenna, S82 GAP7 batch f111, #6479):
//
//	"When this creature enters, exile target creature. Its controller seeks
//	 a creature card."
//
// "Its controller" is the exiled creature's controller as it left the
// battlefield (CR 608.2h); a target that is gone does nothing at all (CR
// 608.2b). The controller seeks from their own library (seek.go, seam
// S7-03).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7c5df0e0-6836-4513-838d-4b5250985d1d",
		Name:         "Obscura Polymorphist",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisEnters("Obscura Polymorphist — exile target creature; its controller seeks a creature card",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					for _, t := range ctx.LegalTargets() {
						c, ok := g.LookupCardForEffect(t.ID)
						if !ok || t.Kind != game.TargetCard {
							continue
						}
						victim := c.Controller
						if err := (effects.ExileTarget{Target: t.ID}).Apply(ctx); err != nil {
							return err
						}
						return effects.Seek{Player: victim, N: 1, Match: func(c game.Card) bool { return c.IsCreature() }}.Apply(ctx)
					}
					return nil
				}), effects.TargetCreature("target creature")),
		},
	})
}
