package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// s82_gap7_f245_helpers.go — shared pieces of GAP7 batch f245 (#6479).

// StopBeingDayOrNight is "it stops being day or night" (The Weekly Princess).
type StopBeingDayOrNight struct{}

func (StopBeingDayOrNight) Apply(ctx *Context) error {
	ctx.Game.StopBeingDayOrNightForEffect()
	return nil
}

// NightBecameDay is the condition "night becomes day" (CR 731.1a): the
// designation flipped and the new one is day.
func NightBecameDay(ev game.Event, _ *game.Card, _ game.Characteristic, _ *game.Game) bool {
	return game.DayNightFlipped(ev) && ev.Label == string(game.DesignationDay)
}

// WheneverNightBecomesDay is the trigger half of "Whenever night becomes day,
// <effect>". Every player's copy of the permanent triggers.
func WheneverNightBecomesDay(label string, effect Effect) game.TriggeredAbility {
	return On(game.EventDayNightChanged, NightBecameDay, label, effect)
}
