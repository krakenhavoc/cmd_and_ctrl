package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Agent of Raffine — Creature — Human Rogue {U}, 1/2 (Alchemy: New Capenna;
// S82 GAP8 batch g062, seam S8-34, #6479):
//
//	"{2}, {T}: Choose target opponent. Conjure a duplicate of the top card
//	 of their library into your hand. It perpetually gains prismatic. Then
//	 they exile the top card of their library face down."
//
// The duplicate (S7-13) is of the card that is on top as the ability
// resolves, with prismatic (S8-34); that same card is then exiled face down
// (no player may look at it, CR 406.3). An empty library duplicates and
// exiles nothing.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0fc93bc8-b3d4-4161-b6a8-385fac1525b4",
		Name:         "Agent of Raffine",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}, {T}: Choose target opponent. Conjure a duplicate of the top card of their library into your hand. It perpetually gains prismatic. Then they exile the top card of their library face down.",
			Cost:    effects.Plus(effects.ManaCost("{2}"), effects.TapCost()),
			Targets: effects.TargetPlayer("target opponent", effects.Opponent()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				for _, t := range ctx.LegalTargets() {
					if t.Kind != game.TargetPlayer {
						continue
					}
					p := g.PlayerByIDForEffect(t.ID)
					if p == nil || p.Library == nil || p.Library.Size() == 0 {
						return nil
					}
					top, _ := p.Library.Top()
					if _, err := effects.ConjureDuplicatesWithPrismatic(ctx, ctx.Controller(), game.ZoneHand, top.InstanceID); err != nil {
						return err
					}
					_, err := g.ExileTopFaceDownForEffect(t.ID, 1)
					return err
				}
				return nil
			},
		}},
	})
}
