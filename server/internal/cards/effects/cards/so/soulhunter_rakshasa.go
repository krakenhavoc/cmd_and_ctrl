package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Soulhunter Rakshasa — Creature — Demon {3}{B}{B}, 5/5 (Arena Beta, S82
// gap7 f084, #6479):
//
//	"This creature can't block.
//	 When this creature enters, if you cast it from your hand, it deals 1
//	 damage to target opponent for each Swamp you control."
//
// The restriction is on itself (Ashenmoor Gouger's RestrictSelf). The trigger
// is Hypnox's: an intervening "if you cast it from your hand" (CR 603.4),
// judged as the creature enters and again as the trigger resolves, with the
// opponent chosen as it goes on the stack. The Swamps are counted as it
// resolves, through the layers, so a land that is a Swamp counts; the damage
// is dealt by this creature, read from last-known information if it has left.
//
// No simplification.
func init() {
	const label = "Soulhunter Rakshasa — 1 damage to target opponent for each Swamp you control"
	effects.Register(effects.Spec{
		OracleID:     "0f26be86-eab1-45fd-8b69-5ecff2565c60",
		Name:         "Soulhunter Rakshasa",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.RestrictSelf(game.CantBlock)},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.On(game.EventETB, func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
					return effects.B06SelfETB(ev, source, lki, g) && effects.B30CastFromHand(g, source.InstanceID)
				}, label, func(g *game.Game, item *game.StackItem) error {
					if !effects.B30CastFromHand(g, item.SourceCardID) {
						return nil
					}
					ctx := effects.NewContext(g, item)
					t, ok := ctx.ClauseTarget(0)
					if !ok || t.Kind != game.TargetPlayer || !ctx.IsTargetLegal(t) {
						return nil
					}
					swamp := ctx.TextSubtype("Swamp")
					n := effects.CountControlled(g, item.Controller, func(c game.Card) bool { return c.IsLand() && c.HasSubtype(swamp) })
					return effects.DealDamage{Source: item.SourceCardID, Target: t.ID, Amount: n}.Apply(ctx)
				}),
				effects.TargetPlayer("target opponent", effects.Opponent())),
		},
	})
}
