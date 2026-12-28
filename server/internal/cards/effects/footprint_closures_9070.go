package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// footprint_closures_9070.go — draw, life and counter closures from #9070
// (the trig114 audit) as Do steps that declare their footprints. Each does
// what the closure it replaces did.

// CounterOnTheTurnedFaceUp is "put N <kind> counters on it" on a "whenever
// a creature is turned face up" row (Salt Road Ambushers): the permanent
// that was turned up, while it is still that object on the battlefield (CR
// 400.7) and still a creature.
//
// Its footprint is game.FootprintCounterOnSubject.
type CounterOnTheTurnedFaceUp struct {
	Kind string
	N    int
}

func (s CounterOnTheTurnedFaceUp) Apply(ctx *Context) error {
	info, ok := ctx.TriggeringPermanent()
	id := ctx.Trigger().Event.CardID
	c, found := ctx.Game.LookupCardForEffect(id)
	if !ok || info.Left || !found || !c.IsCreature() {
		return nil
	}
	return AddCounter{Target: id, Kind: s.Kind, N: s.N}.Apply(ctx)
}

func (s CounterOnTheTurnedFaceUp) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintCounterOnSubject, N: s.N, Counter: s.Kind}, s.N > 0 && s.Kind != ""
}

// TheLandPlayerDraws is "that player draws N cards" on a "whenever a player
// plays a land" row (Horn of Greed): the player who played it, the
// triggering EventZoneMove's Actor.
//
// Its footprint is game.FootprintCasterDraws, which reads a land play as it
// reads a cast.
type TheLandPlayerDraws struct {
	N int
}

func (s TheLandPlayerDraws) Apply(ctx *Context) error {
	return DrawCards{Player: ctx.Trigger().Event.Actor, N: s.N}.Apply(ctx)
}

func (s TheLandPlayerDraws) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintCasterDraws, N: s.N}, s.N > 0
}

// EachPlayerDrawsCards is "each player draws N cards" (Scrawling Crawler's
// upkeep): B05EachPlayerDraws as a step. Its footprint is
// game.FootprintDrawEachPlayer.
type EachPlayerDrawsCards struct {
	N int
}

func (s EachPlayerDrawsCards) Apply(ctx *Context) error {
	return B05EachPlayerDraws(ctx.Game, ctx.Item, s.N)
}

func (s EachPlayerDrawsCards) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintDrawEachPlayer, N: s.N}, s.N > 0
}

// EachPlayerDrawsACardAndLosesALife is "each player draws a card and loses
// 1 life" (Stormfist Crusader): B18EachPlayerDrawsAndLosesLife as a step.
//
// Its footprint is the draw, the controller's loss and each opponent's. The
// players take theirs in turn within one resolution, so nothing lands
// between two of them.
type EachPlayerDrawsACardAndLosesALife struct{}

func (EachPlayerDrawsACardAndLosesALife) Apply(ctx *Context) error {
	return B18EachPlayerDrawsAndLosesLife(ctx.Game, ctx.Item)
}

func (EachPlayerDrawsACardAndLosesALife) footprints() ([]game.FootprintStep, bool) {
	return []game.FootprintStep{
		{Kind: game.FootprintDrawEachPlayer, N: 1},
		{Kind: game.FootprintLoseLife, N: 1},
		{Kind: game.FootprintLoseLifeEachOpponent, N: 1},
	}, true
}

// CondAnyPlayerLostLife is "if a player lost AtLeast or more life this
// turn" (Y'shtola, Night's Blessed): any player, the item's controller and
// one who has left the game included.
type CondAnyPlayerLostLife struct{ AtLeast int }

func (c CondAnyPlayerLostLife) Holds(ctx *Context) bool {
	return B24AnyPlayerLostAtLeastThisTurn(ctx.Game, max(c.AtLeast, 1))
}

func (c CondAnyPlayerLostLife) Condition() (game.FootprintStep, bool) {
	return CondStep(game.FootprintCondAnyPlayerLostLife, max(c.AtLeast, 1)), true
}
