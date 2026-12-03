package cardsto

import (
	"strconv"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tomakul Phoenix — Creature — Phoenix {1}{R}{R}, 2/2 (Alchemy: Dominaria
// United, S82 GAP7 f119, #6479):
//
//	"Flying, haste
//	 When Tomakul Phoenix dies, it perpetually gets +2/+2.
//	 At the beginning of combat on your turn, you may pay {X}{R}, where X is
//	 Tomakul Phoenix's power. If you do, return it from your graveyard to the
//	 battlefield."
//
// The first trigger changes the card where it now is, in the graveyard, if it
// is still that object (CR 400.7). The second works only from the graveyard
// (an ability of a card there: you are its owner) and X is its power there,
// +2/+2 per death included, read as the trigger resolves; the payment is {X}{R}
// and the card returns only if it is still in the graveyard.
//
// No simplification.
var tomakulPhoenixPaid = effects.PayUnlessBranches("pay-unless/gap7-f119-tomakul-phoenix-return",
	func(ctx *effects.Context, r game.PayUnlessAnswer) error {
		for _, o := range r.Objects {
			c, ok := ctx.Game.LookupCardForEffect(o.ID)
			z := ctx.Game.FindCardZoneForEffect(o.ID)
			if !ok || c.ObjectEpoch != o.Epoch || z == nil || z.Kind != game.ZoneGraveyard {
				continue
			}
			if err := (effects.ReturnFromGraveyard{Target: o.ID, Dest: game.ZoneBattlefield}).Apply(ctx); err != nil {
				return err
			}
		}
		return nil
	}, nil)

func tomakulPhoenixOffer(g *game.Game, item *game.StackItem) error {
	c, ok := g.LookupCardForEffect(item.SourceCardID)
	z := g.FindCardZoneForEffect(item.SourceCardID)
	if !ok || z == nil || z.Kind != game.ZoneGraveyard {
		return nil
	}
	cost := "{R}"
	if x := c.Effective().Power; x > 0 {
		cost = "{" + strconv.Itoa(x) + "}{R}"
	}
	return effects.MayPay{
		Chooser:      item.Controller,
		Cost:         cost,
		Question:     "Tomakul Phoenix — pay " + cost + " to return it to the battlefield?",
		InThisStep:   true,
		Then:         tomakulPhoenixPaid,
		CarryObjects: []game.ObjectRef{{ID: item.SourceCardID, Epoch: c.ObjectEpoch}},
	}.Apply(effects.NewContext(g, item))
}

func init() {
	effects.Register(effects.Spec{
		OracleID:        "ee853994-e3e6-4b9c-84fd-7c5cb9a8db88",
		Name:            "Tomakul Phoenix",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "haste"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisDies("Tomakul Phoenix — it perpetually gets +2/+2", func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				z := g.FindCardZoneForEffect(item.SourceCardID)
				if z == nil || z.Kind != game.ZoneGraveyard || !effects.SameGraveyardObject(z, item) {
					return nil
				}
				return effects.PerpetuallyModifyCard(ctx, item.SourceCardID, game.ModifyPTMod(2, 2))
			}),
			effects.InGraveyard(effects.AtBeginningOfYourCombat("Tomakul Phoenix — you may pay {X}{R}, where X is its power; if you do, return it from your graveyard to the battlefield", tomakulPhoenixOffer)),
		},
	})
}
