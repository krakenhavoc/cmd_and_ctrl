package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// energy_batch_d_helpers.go — shared bodies for ADR 0129 PR 1's energy
// cards.

// YouGetThatManyEnergy is "you get that many {E}" on a trigger whose
// event carries the amount: the combat damage dealt (Peema Trailblazer,
// Empyreal Voyager, Aurora Shifter), the life gained (Sphinx of the
// Revelation). It is an effects.Do of GetEnergyThatMany, so the row
// declares its step to the trigger-order check (#8573).
var YouGetThatManyEnergy = Do(GetEnergyThatMany{})

// GetEnergyThatMany is "you get that many {E}": the item's controller
// gets as many energy counters as its triggering event's Amount. The
// event is frozen on the item as the trigger is put on the stack, so
// the amount is a constant of the item whatever resolves before it.
type GetEnergyThatMany struct{}

func (GetEnergyThatMany) Apply(ctx *Context) error {
	if ctx.Item == nil || ctx.Item.Trigger == nil || ctx.Item.Trigger.Event.Amount <= 0 {
		return nil
	}
	return GetEnergy{N: ctx.Item.Trigger.Event.Amount}.Apply(ctx)
}

// Its footprint is GetEnergy's step. The check reads no count off an
// energy step (it emits EventPlayerCounterPlaced and nothing else), so
// N stays 0: the amount is the event's, frozen on the item.
func (GetEnergyThatMany) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintEnergy}, true
}
