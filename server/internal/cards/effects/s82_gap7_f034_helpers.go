package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f034_helpers.go — S82 gap7 batch f034 (#6479).
//
//	Predatory Sludge  "As Predatory Sludge enters the battlefield, choose a
//	                  permanent you don't control. When the chosen permanent
//	                  is put into a graveyard from the battlefield, conjure a
//	                  card named Predatory Sludge into your hand."

// ChooseRequiredPermanentAsEnters builds the Spec.AsEnters for "As this
// permanent enters, choose a [permanent matching P]" (CR 614.12): the
// controller must pick one when any qualifies, unlike ChoosePermanentAsEnters'
// "you may choose". The answer is stored on the permanent as the object it
// was (game.Card.ChosenPermanent).
func ChooseRequiredPermanentAsEnters(question string, p CardPredicate) func(*game.Card, *Context) error {
	return func(card *game.Card, ctx *Context) error {
		var ids []uuid.UUID
		for _, c := range ctx.Game.BattlefieldCardsForEffect() {
			if c.InstanceID != card.InstanceID && p(ctx.Game, card.Controller, c) {
				ids = append(ids, c.InstanceID)
			}
		}
		ctx.Game.QueueChooseRequiredPermanentAsEntersForEffect(card.Controller, card.InstanceID, question, ids)
		return nil
	}
}

// WhenTheChosenPermanentIsPutIntoAGraveyard is "When the chosen permanent is
// put into a graveyard from the battlefield, <effect>": the permanent chosen
// as this one entered, as the object it was (CR 400.7), moving from the
// battlefield to a graveyard. A token counts: it is put into a graveyard
// before it ceases to exist (CR 111.7).
func WhenTheChosenPermanentIsPutIntoAGraveyard(label string, effect Effect) game.TriggeredAbility {
	return On(game.EventLTB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		ref := source.ChosenPermanent
		if ev.Kind != game.EventLTB || ref.ID == uuid.Nil || ev.CardID != ref.ID || ev.NewZone != game.ZoneGraveyard {
			return false
		}
		info, ok := g.LastKnownPermanentForEffect(ev.CardID)
		return !ok || info.Epoch == ref.Epoch
	}, label, effect)
}
