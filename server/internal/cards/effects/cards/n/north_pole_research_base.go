package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// North Pole Research Base — Plane — Earth (Doctor Who, #5473):
//
//	"At the beginning of your upkeep, target opponent draws a card and creates
//	 a Treasure token.
//	 Whenever chaos ensues, create a 2/2 white Alien creature token. When you
//	 do, tap target nontoken creature an opponent controls. Put a stun counter
//	 on it."
//
// The upkeep half targets an opponent and acts on that player (the draw and
// the Treasure are theirs). The chaos half is a reflexive trigger (CR 603.12)
// with its own target, Cryotheory Adept's tap-and-stun body.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a2dfbb3e-3d5f-4b6a-b910-4c7b0c9dc17a",
		Name:         "North Pole Research Base",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.AtYourUpkeep("North Pole Research Base — target opponent draws a card and creates a Treasure token",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					for _, t := range ctx.LegalTargets() {
						if t.Kind != game.TargetPlayer {
							continue
						}
						if err := (effects.DrawCards{Player: t.ID, N: 1}).Apply(ctx); err != nil {
							return err
						}
						return effects.CreateToken{Controller: t.ID, Template: effects.TreasureToken(), N: 1}.Apply(ctx)
					}
					return nil
				}), effects.TargetPlayer("target opponent", effects.Opponent())),
			effects.WheneverChaosEnsues("North Pole Research Base — create a 2/2 white Alien creature token; when you do, tap target nontoken creature an opponent controls and put a stun counter on it",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					if err := (effects.CreateToken{Template: effects.TokenCard("2/2 white Alien"), N: 1}).Apply(ctx); err != nil {
						return err
					}
					return effects.WhenYouDo("North Pole Research Base — tap target nontoken creature an opponent controls and put a stun counter on it", northPoleTapStunBody).Apply(ctx)
				}),
		},
	})
}

var northPoleTapStunBody = game.ReflexiveBody("north-pole-research-base/tap-stun", effects.SimpleBody(effects.TapTargetAndStunIt),
	effects.ConstTargets(func() *game.TargetSpec {
		return effects.TargetCreature("target nontoken creature an opponent controls", effects.Not(effects.IsTokenPredicate()), effects.OpponentControls())
	}))
