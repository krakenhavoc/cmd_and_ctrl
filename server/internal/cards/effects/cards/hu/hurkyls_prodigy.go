package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Hurkyl's Prodigy — Creature — Human Soldier {2}{U}, 1/4 (Alchemy: The
// Brothers' War, S82 GAP7 f118, #6479):
//
//	"When Hurkyl's Prodigy enters, create a tapped Powerstone token.
//	 Whenever Hurkyl's Prodigy attacks, you may pay {2}. If you do, Hurkyl's
//	 Prodigy can't be blocked this turn and it perpetually gets +2/+0."
//
// The payment is made as the trigger resolves; paid, the Prodigy (if it is
// still the object that attacked, CR 400.7) can't be blocked this turn and its
// card gets +2/+0 for good (S7-04).
//
// No simplification.
var hurkylsProdigyPaid = effects.PayUnlessBranches("pay-unless/gap7-f118-hurkyls-prodigy",
	func(ctx *effects.Context, r game.PayUnlessAnswer) error {
		for _, o := range r.Objects {
			c, ok := ctx.Game.LookupCardForEffect(o.ID)
			if !ok || c.ObjectEpoch != o.Epoch || !effects.OnBattlefield(ctx.Game, o.ID) {
				continue
			}
			if err := (effects.RestrictUntilEOT{Target: o.ID, Restrictions: game.CantBeBlocked, Label: "Hurkyl's Prodigy — can't be blocked"}).Apply(ctx); err != nil {
				return err
			}
			if err := effects.PerpetuallyModifyCard(ctx, o.ID, game.ModifyPTMod(2, 0)); err != nil {
				return err
			}
		}
		return nil
	}, nil)

func init() {
	effects.Register(effects.Spec{
		OracleID:     "6b40ccee-0ff3-4a19-8937-57002f5b0066",
		Name:         "Hurkyl's Prodigy",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Hurkyl's Prodigy — create a tapped Powerstone token",
				effects.Do(effects.CreateTokenAdvanced{Spec: effects.Token(effects.PowerstoneToken()).EntersTapped(), N: 1})),
			effects.WheneverThisAttacks("Hurkyl's Prodigy — you may pay {2}; if you do, it can't be blocked this turn and perpetually gets +2/+0", func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				c, ok := g.LookupCardForEffect(item.SourceCardID)
				if !ok {
					return nil
				}
				return effects.MayPay{
					Chooser:      item.Controller,
					Cost:         "{2}",
					Question:     "Hurkyl's Prodigy — pay {2}? It can't be blocked this turn and perpetually gets +2/+0",
					Then:         hurkylsProdigyPaid,
					CarryObjects: []game.ObjectRef{{ID: item.SourceCardID, Epoch: c.ObjectEpoch}},
				}.Apply(ctx)
			}),
		},
	})
}
