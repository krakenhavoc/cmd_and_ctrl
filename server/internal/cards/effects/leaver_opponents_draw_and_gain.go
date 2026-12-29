package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// EachOpponentOfTheLeaverDrawsAndGains is "each of its controller's
// opponents draws N cards and gains Life life" on a leaves-the-battlefield
// trigger, where "its" is the permanent that left (Bounty Board, #9897).
// The controller is the one the exit stamped as the permanent last existed
// (CR 603.10a), or the card's controller where the exit carries no stamp.
// Each opponent draws and then gains, in turn order.
//
// It declares FootprintLeaverOpponentsDraw and
// FootprintLeaverOpponentsGainLife. The trigger-order check reads both only
// from a stamped exit, so an unstamped one still asks.
type EachOpponentOfTheLeaverDrawsAndGains struct {
	N, Life int
}

func (s EachOpponentOfTheLeaverDrawsAndGains) Apply(ctx *Context) error {
	item := ctx.Item
	if s.N <= 0 || s.Life <= 0 || item == nil || item.Trigger == nil || item.Trigger.Event.Kind != game.EventLTB {
		return nil
	}
	ev := item.Trigger.Event
	dead, ok := ctx.Game.LookupCardForEffect(ev.CardID)
	if !ok {
		if _, known := ev.LeftUnderControlOf(); !known {
			return nil
		}
	}
	of := LeftUnderControlOf(ev, dead)
	var err error
	EachOpponent(ctx.Game, of, func(opp uuid.UUID) bool {
		if err = (DrawCards{Player: opp, N: s.N}).Apply(ctx); err != nil {
			return true
		}
		err = GainLife{Player: opp, Amount: s.Life}.Apply(ctx)
		return err != nil
	})
	return err
}

func (s EachOpponentOfTheLeaverDrawsAndGains) footprints() ([]game.FootprintStep, bool) {
	return []game.FootprintStep{
		{Kind: game.FootprintLeaverOpponentsDraw, N: s.N},
		{Kind: game.FootprintLeaverOpponentsGainLife, N: s.Life},
	}, s.N > 0 && s.Life > 0
}
