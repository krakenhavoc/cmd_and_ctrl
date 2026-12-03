package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Richlau, Headmaster — Legendary Creature — Human Advisor {1}{W}{U}, 2/4
// (Alchemy: The Brothers' War, S82 GAP7 f119, #6479):
//
//	"At the beginning of your end step, you may pay {1}. When you do, target
//	 artifact card in your graveyard perpetually gains "This spell costs {1}
//	 less to cast." If it's a creature or Vehicle card, it perpetually gets
//	 +2/+2. Put it into your library second from the top."
//
// "When you do" is a reflexive trigger (CR 603.12) with its own target, chosen
// when the payment is made. As it resolves the artifact card gets the cost
// reduction (S7-04, game/perpetual_cost.go), then +2/+2 if it is a creature or
// Vehicle card, then goes second from the top of your library (a card with an
// owner other than you is not a legal target: it is in YOUR graveyard).
//
// No simplification.
var richlauBody = game.ReflexiveBody("reflexive/gap7-f119-richlau-headmaster",
	effects.SimpleBody(func(g *game.Game, item *game.StackItem) error {
		ctx := effects.NewContext(g, item)
		t, ok := effects.FirstLegalTarget(ctx)
		if !ok || t.Kind != game.TargetCard {
			return nil
		}
		if err := effects.PerpetuallyModifyCard(ctx, t.ID, game.PerpetualCostLessMod(1)); err != nil {
			return err
		}
		if c, ok := g.LookupCardForEffect(t.ID); ok && (c.IsCreature() || c.HasSubtype("Vehicle")) {
			if err := effects.PerpetuallyModifyCard(ctx, t.ID, game.ModifyPTMod(2, 2)); err != nil {
				return err
			}
		}
		return g.TuckToLibraryAtDepthForEffect(t.ID, 2)
	}),
	effects.ConstTargets(func() *game.TargetSpec {
		return effects.TargetCardInGraveyard("target artifact card in your graveyard", effects.YouOwn(), effects.Artifact())
	}))

var richlauPaid = effects.PayUnlessBranches("pay-unless/gap7-f119-richlau-headmaster",
	func(ctx *effects.Context, _ game.PayUnlessAnswer) error {
		return effects.WhenYouDo("Richlau, Headmaster — target artifact card in your graveyard perpetually gains \"This spell costs {1} less to cast\"; put it second from the top of your library", richlauBody).Apply(ctx)
	}, nil)

func init() {
	effects.Register(effects.Spec{
		OracleID:     "71be14da-e907-4316-9e74-f085f37d3e6a",
		Name:         "Richlau, Headmaster",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourEndStep("Richlau, Headmaster — you may pay {1}", func(g *game.Game, item *game.StackItem) error {
				return effects.MayPay{
					Chooser:  item.Controller,
					Cost:     "{1}",
					Question: "Richlau, Headmaster — pay {1}? When you do, target artifact card in your graveyard perpetually gains a cost reduction",
					Then:     richlauPaid,
				}.Apply(effects.NewContext(g, item))
			}),
		},
	})
}
