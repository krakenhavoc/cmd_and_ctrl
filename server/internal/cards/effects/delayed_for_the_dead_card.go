package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// ScheduleForTheDeadCard is the effect of a "whenever a creature dies,
// return it … at the beginning of the next end step" row (Agyrem, #8089):
// one delayed trigger at the next end step naming the card the triggering
// EventLTB moved, as it sits in the graveyard now (its object epoch, CR
// 400.7), with Body as what the delayed trigger does. A card that has
// left the graveyard by the time the item resolves, or a token, schedules
// nothing.
//
// Scheduling emits no event (ScheduleDelayedTriggerForEffect) and changes
// nothing but the table of waiting delayed triggers, so its footprint
// (game.FootprintScheduleForEventCard) reads the event's card and writes
// nothing. The delayed trigger is ordered on its own when it triggers.
type ScheduleForTheDeadCard struct {
	// Label is the delayed trigger's stack copy.
	Label string
	// Body is what it does when it resolves; its params carry the card.
	Body game.BodyRef
}

func (s ScheduleForTheDeadCard) Apply(ctx *Context) error {
	item := ctx.Item
	if item == nil || item.Trigger == nil || item.Trigger.Event.Kind != game.EventLTB {
		return nil
	}
	g := ctx.Game
	id := item.Trigger.Event.CardID
	z := g.FindCardZoneForEffect(id)
	if z == nil || z.Kind != game.ZoneGraveyard {
		return nil
	}
	c, ok := g.LookupCardForEffect(id)
	if !ok || c.IsToken() {
		return nil
	}
	return ScheduleDelayedTrigger{
		Label:  s.Label,
		Cards:  []uuid.UUID{id},
		Body:   s.Body,
		Params: game.EffectParams{Object: game.ObjectRef{ID: id, Epoch: c.ObjectEpoch}},
	}.Apply(ctx)
}

// Footprint: the step reads the triggering event's card and nothing
// else; a row with no body or label declares none.
func (s ScheduleForTheDeadCard) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintScheduleForEventCard}, s.Label != "" && s.Body.Key() != ""
}
