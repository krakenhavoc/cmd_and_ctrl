package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Wistful Puppeteer — Creature — Human Artificer {3}{U}, 2/2 (Unknown Event, S82
// gap7 f080, #6479):
//
//	"When Wistful Puppeteer enters the battlefield, create an Animated Role
//	 attached to up to one target noncreature artifact you control. (Enchanted
//	 permanent is a 4/4 artifact creature.)
//	 Whenever one or more artifact creatures you control deal combat damage to
//	 an opponent, draw a card."
//
// The Animated Role is a catalog token template (effects.F080AnimatedRoleToken)
// that enchants any permanent and makes it a 4/4 artifact creature (layer 4 and
// 7b). It is created attached (CR 303.7); with no target, or a target that has
// left, nothing is created. The draw is a batched trigger (CR 603.2c): one
// trigger per opponent connected with in a combat damage step, however many
// artifact creatures dealt the damage. The Puppeteer is no artifact itself.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ef833511-08a4-4b65-8145-28a3eb205204",
		Name:         "Wistful Puppeteer",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 1},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.WhenThisEnters("Wistful Puppeteer — create an Animated Role attached to up to one target noncreature artifact you control",
					func(g *game.Game, item *game.StackItem) error {
						ctx := effects.NewContext(g, item)
						id, ok := effects.B16FirstLegalTargetCard(ctx)
						if !ok {
							return nil
						}
						return effects.F080CreateAnimatedRole(ctx, id)
					}),
				effects.TargetPermanent("up to one target noncreature artifact you control", effects.Artifact(), effects.Noncreature(), effects.YouControl()).WithCount(0, 1)),
			effects.CombatDamageOnly(effects.OncePerBatchPerPlayer(effects.On(game.EventDealDamage,
				func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
					if !g.IsOpponent(source.Controller, ev.Target) || !effects.CombatDamageToPlayerBy(ev, source.Controller, g) {
						return false
					}
					c, ok := g.LookupCardForEffect(ev.Source)
					return ok && c.IsArtifact()
				},
				"Wistful Puppeteer — draw a card", effects.Do(effects.DrawCards{N: 1})))),
		},
	})
}
