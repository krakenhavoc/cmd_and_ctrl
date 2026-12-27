package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// token_then_counters.go — "create a <token>. Put N +1/+1 counters on it"
// as one step the trigger-order check can read (#8673, trig98).

// CreateTokenThenPutPlusOneCounters is "create a <Template> token. Put N
// +1/+1 counters on it" for the item's controller: Deekah, Fractal
// Theorist's magecraft, where N is "that spell's mana value"
// (FromTriggeringSpellMV: the spell on the stack with its announced X, or
// as it last existed there, CR 608.2h, SocB4TriggeringSpellManaValue).
//
// The token is created first and the counters are then PUT on it, as
// printed, rather than it entering with them. The counters ride the
// creation's keyed continuation, so a creation that waits on a question
// (a CR 616 order) is a restore point and still gets them, and a doubled
// creation puts N on each token it made. With N = 0 the token is a 0/0
// Fractal and dies to CR 704.5f, as in paper.
type CreateTokenThenPutPlusOneCounters struct {
	Template              game.Card
	N                     int
	FromTriggeringSpellMV bool
}

func (s CreateTokenThenPutPlusOneCounters) Apply(ctx *Context) error {
	n := s.N
	if s.FromTriggeringSpellMV {
		n = SocB4TriggeringSpellManaValue(ctx.Game, ctx.Item)
	}
	return ctx.Game.CreateTokensKeyedForEffect(game.TokenCreation{
		Controller: ctx.Controller(),
		Groups:     []game.TokenGroup{{Template: ctx.TextToken(s.Template), Count: 1}},
	}, WithN(ctx.ItemTail(tokenThenPlusOneCounters), n))
}

// The step is the token's creation (FootprintCreateToken) with the
// counters it then puts on that token (addTokenCountersLocked).
func (s CreateTokenThenPutPlusOneCounters) Footprint() (game.FootprintStep, bool) {
	step := game.FootprintTokenStep(game.FootprintCreateToken, 1, s.Template)
	step.TokenPlusOneCounters = s.N
	step.TokenCountersFromSpellMV = s.FromTriggeringSpellMV
	return step, s.N > 0 || s.FromTriggeringSpellMV
}

// tokenThenPlusOneCounters puts the tail's N +1/+1 counters on each token
// the creation landed. An on-disk key: never renamed, never reused.
var tokenThenPlusOneCounters = CardTail("token-then-counters/plus-one", func(ctx *Context, o game.TailOutcome) error {
	n := o.Tail.N
	if n <= 0 {
		return nil
	}
	for _, id := range o.IDs {
		if id == uuid.Nil || !OnBattlefield(ctx.Game, id) {
			continue
		}
		if err := (AddCounter{Target: id, Kind: game.CounterPlusOne, N: n}).Apply(ctx.AsGroupMember()); err != nil {
			return err
		}
	}
	return nil
})
