package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f125_helpers.go — S82 GAP7 batch f125 (#6479): perpetual changes
// (seam S7-04), Alchemy: Innistrad: Midnight Hunt cards.

// Gap7F125CreatureCardsInHandGrow is "creature cards in your hand perpetually
// get +p/+t": every creature card in the effect controller's hand as it is
// read now.
func Gap7F125CreatureCardsInHandGrow(ctx *Context, p, t int) error {
	pl := ctx.Game.PlayerByIDForEffect(ctx.Controller())
	if pl == nil || pl.Hand == nil {
		return nil
	}
	var cards []game.Card
	for _, c := range pl.Hand.Cards {
		if c.IsCreature() {
			cards = append(cards, c)
		}
	}
	for _, c := range cards {
		if err := PerpetuallyModifyCard(ctx, c.InstanceID, game.ModifyPTMod(p, t)); err != nil {
			return err
		}
	}
	return nil
}
