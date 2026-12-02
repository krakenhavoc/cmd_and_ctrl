package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// s82_gap5_d082_helpers.go — shapes of gap batch d082 (#5595, S82).

// GrowAtEachEndStepIfItDealtDamageToAnOpponent is "At the beginning of each end
// step, if this creature dealt damage to an opponent this turn, put a +1/+1
// counter on it" (Dunerider Outlaw): an intervening "if" (CR 603.4), checked as
// the step begins and again as the ability resolves.
func GrowAtEachEndStepIfItDealtDamageToAnOpponent(name string) game.TriggeredAbility {
	dealt := func(g *game.Game, source *game.Card) bool {
		return OldB873DealtDamageToAnOpponentThisTurn(g, source)
	}
	t := AtEachStep(game.StepEnd, name+" — put a +1/+1 counter on it",
		Do(CounterOnThis{Kind: game.CounterPlusOne, N: 1}))
	when := t.AppliesTo
	t.AppliesTo = func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
		return dealt(g, source) && (when == nil || when(ev, source, lki, g))
	}
	return InterveningIf(CondBoard{Name: "this creature dealt damage to an opponent this turn", Test: func(ctx *Context) bool {
		src, ok := ctx.Game.LookupCardForEffect(ctx.Source())
		return ok && dealt(ctx.Game, &src)
	}}, t)
}
