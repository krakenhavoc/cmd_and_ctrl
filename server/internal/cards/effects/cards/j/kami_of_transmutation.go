package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Kami of Transmutation — Creature — Spirit {1}{W}, 2/2 (Alchemy: Neon
// Dynasty; S82 GAP7 batch f127, #6479):
//
//	"When Kami of Transmutation enters or leaves the battlefield, choose
//	 one —
//	 • Each permanent card in your hand perpetually becomes an artifact in
//	   addition to its other types.
//	 • Each permanent card in your hand perpetually becomes an enchantment
//	   in addition to its other types."
//
// One modal ability with two events (enters, leaves). The permanent cards
// are the ones in the controller's hand as it resolves (a card that is not
// an instant or sorcery); each gets the type perpetually (S7-04), so it
// stays an artifact or an enchantment in every zone.
//
// No simplification.
func init() {
	kami := effects.WhenThisEntersOrLeaves("Kami of Transmutation — choose one",
		func(*game.Game, *game.StackItem) error { return nil })
	kami.Modes = effects.ChooseOne(
		effects.ModeDoing("Each permanent card in your hand perpetually becomes an artifact in addition to its other types.", nil,
			func(_ *game.StackItem, ctx *effects.Context, _ int) error {
				return kamiOfTransmutationBecomes(ctx, "Artifact")
			}),
		effects.ModeDoing("Each permanent card in your hand perpetually becomes an enchantment in addition to its other types.", nil,
			func(_ *game.StackItem, ctx *effects.Context, _ int) error {
				return kamiOfTransmutationBecomes(ctx, "Enchantment")
			}),
	)
	effects.Register(effects.Spec{
		OracleID:     "165c15b2-16be-4bb5-a2d8-a46eaf570579",
		Name:         "Kami of Transmutation",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{kami},
	})
}

func kamiOfTransmutationBecomes(ctx *effects.Context, cardType string) error {
	p := ctx.Game.PlayerByIDForEffect(ctx.Controller())
	if p == nil || p.Hand == nil {
		return nil
	}
	var ids []game.Card
	for _, c := range p.Hand.Cards {
		if effects.IsPermanentCard(c) {
			ids = append(ids, c)
		}
	}
	for _, c := range ids {
		if err := ctx.Game.PerpetuallyModifyForEffect(c.InstanceID, "Kami of Transmutation", game.AddTypesMod(cardType)); err != nil {
			return err
		}
	}
	return nil
}
