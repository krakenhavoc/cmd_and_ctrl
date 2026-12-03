package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// A Premonition of Your Demise — Scheme (Duskmourn Commander, GAP7 batch
// f214, seam S7-19, ADR 0231):
//
//	"When you set this scheme in motion, reveal the top two cards of your
//	 library and put them into your hand. When you reveal one or more
//	 nonland cards this way, this scheme deals damage equal to their total
//	 mana value to any target."
//
// The reveal and the move are one resolution; the total mana value of the
// nonland cards revealed is fixed then and rides the reflexive trigger
// (CR 603.12), which chooses its any-target as it is put on the stack.
// The scheme is the damage's source (CR 314.7). A reveal of lands only
// triggers nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3bf0b82f-6333-4083-8e27-e5c191fb3d54",
		Name:         "A Premonition of Your Demise",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouSetThisSchemeInMotion("A Premonition of Your Demise — reveal the top two cards of your library and put them into your hand",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					me := ctx.Controller()
					revealed := g.RevealTopOfLibraryForEffect(me, ctx.Source(), 2, "A Premonition of Your Demise — reveal the top two cards")
					total, nonland := 0, 0
					for _, id := range revealed {
						if c, ok := g.LookupCardForEffect(id); ok && !c.IsLand() {
							nonland++
							total += c.ManaValue()
						}
					}
					g.TakeFromLibraryToHandForEffect(me, revealed)
					if nonland == 0 {
						return nil
					}
					return effects.ReflexiveTrigger{
						Label:  "A Premonition of Your Demise — deals damage equal to their total mana value to any target",
						Body:   aPremonitionOfYourDemiseDamage,
						Params: game.EffectParams{Amount: total},
					}.Apply(ctx)
				}),
		},
	})
}

// aPremonitionOfYourDemiseDamage is the reflexive half: Params.Amount
// damage to the any-target. An on-disk key: never renamed, never reused.
var aPremonitionOfYourDemiseDamage = game.ReflexiveBody("a-premonition-of-your-demise/damage", effects.BreechesBlastEffect, effects.ConstTargets(effects.TargetAny))
