package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_rpr_b19_helpers.go — shared bodies for the S82 reprint pass,
// batch 19 (#5908).

// rprB19OpponentDrewNotFirstInDrawStep is Xyris's trigger condition:
// "whenever an opponent draws a card except the first one they draw in
// each of their draw steps" — the draw half of Orcish Bowmasters'
// condition. Only the first completed draw of an opponent's own draw
// step is exempt.
func RprB19OpponentDrewNotFirstInDrawStep(ev game.Event, source *game.Card, ch game.Characteristic, g *game.Game) bool {
	return ev.Kind == game.EventDrawCard && ByAnOpponent(ev, source, ch, g) &&
		!g.FirstCompletedDrawInOwnDrawStepForEffect(ev.Actor)
}

// rprB19XHydraKey is the step record Zaxara's trigger kept before #9531.
const rprB19XHydraKey = "zaxara-the-exemplary/hydra"

// rprB19HydraWithXCountersSteps is "create a 0/0 green Hydra creature
// token, then put X +1/+1 counters on it" for a cast trigger: X is the
// announced value of the spell that triggered it, read from the spell on
// the stack or its last-known information (CR 608.2h).
func RprB19HydraWithXCountersSteps() []Applier {
	return createThenCountersSteps(rprB19XHydraKey, "0/0 green Hydra", 1, func(ctx *Context) int {
		x, _ := ctx.Game.SpellXValueForEffect(ctx.Trigger().Event.CardID)
		return x
	})
}
