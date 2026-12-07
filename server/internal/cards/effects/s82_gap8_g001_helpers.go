package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap8_g001_helpers.go — shared pieces for GAP8 batch g001 (S82, #6479).

// Gap8BoonCreatureSpellWithoutFlyingGainsFlying is a boon's one triggered
// ability, "When you cast a creature spell without flying, it perpetually
// gains flying" (Lulu, Forgetful Hollyphant). Flying is read through the
// spell's layered view as it is cast, and the keyword goes on the card only
// while it is still that spell (CR 400.7). The boon is
// EmblemSpec{Boon: true}, so it triggers once and is gone.
func Gap8BoonCreatureSpellWithoutFlyingGainsFlying(label string) game.TriggeredAbility {
	t := On(game.EventCast, YouCast(And(Creature(), WithoutKeyword("flying"))), label, func(g *game.Game, item *game.StackItem) error {
		obj := item.Params.Object
		c, ok := g.LookupCardForEffect(obj.ID)
		if !ok || c.ObjectEpoch != obj.Epoch {
			return nil
		}
		return g.GainKeywordPerpetuallyForEffect(obj.ID, "flying")
	})
	t.Build = func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, label)
		item.Params.Object = game.ObjectRef{ID: ev.CardID, Epoch: g.ObjectEpochForEffect(ev.CardID)}
		return item
	}
	return t
}
