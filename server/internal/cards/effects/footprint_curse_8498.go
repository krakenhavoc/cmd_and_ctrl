package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// footprint_curse_8498.go — the attacking opponent's half of a Curse's
// "Each opponent attacking that player does the same", as Do steps that
// declare a footprint (#8498, game/attacking_opponent_footprint.go).
//
// Each step does its effect for TheAttackingOpponent, and nothing when
// there is none: the Curse's controller attacked, or the attacker has
// left the game. CurseYouAndEachAttackingOpponentDo puts one beside the
// controller's own step, so the Curse's one ability declares both halves.

// TheAttackingOpponent is the attacking player of a Curse's attack
// trigger when that player is an opponent of the item's controller and
// still in the game, and false otherwise.
func TheAttackingOpponent(ctx *Context) (uuid.UUID, bool) {
	p := TheAttackingPlayer(ctx)
	if p == ctx.Controller() {
		// The Curse's controller attacking is no opponent attacking.
		return uuid.Nil, false
	}
	if pl := ctx.Game.PlayerByIDForEffect(p); pl == nil || pl.Eliminated {
		return uuid.Nil, false
	}
	return p, true
}

// TheAttackingOpponentDraws is "the attacking opponent draws N cards".
type TheAttackingOpponentDraws struct{ N int }

func (s TheAttackingOpponentDraws) Apply(ctx *Context) error {
	p, ok := TheAttackingOpponent(ctx)
	if !ok {
		return nil
	}
	return DrawCards{N: s.N, Player: p}.Apply(ctx)
}

func (s TheAttackingOpponentDraws) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintAttackingOpponentDraws, N: s.N}, s.N > 0
}

// TheAttackingOpponentGainsLife is "the attacking opponent gains N life".
type TheAttackingOpponentGainsLife struct{ N int }

func (s TheAttackingOpponentGainsLife) Apply(ctx *Context) error {
	p, ok := TheAttackingOpponent(ctx)
	if !ok {
		return nil
	}
	return GainLife{Amount: s.N, Player: p}.Apply(ctx)
}

func (s TheAttackingOpponentGainsLife) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintAttackingOpponentGainsLife, N: s.N}, s.N > 0
}

// TheAttackingOpponentCreates is "the attacking opponent creates N
// <token>s". Its footprint is the token step with TokenForAttacker, which
// declares the attacker's token even when the controller attacked and
// the step makes none: one more declared entry, never one fewer.
type TheAttackingOpponentCreates struct {
	Template game.Card
	N        int
}

func (s TheAttackingOpponentCreates) Apply(ctx *Context) error {
	p, ok := TheAttackingOpponent(ctx)
	if !ok {
		return nil
	}
	return CreateToken{Template: s.Template, N: s.N, Controller: p}.Apply(ctx)
}

func (s TheAttackingOpponentCreates) Footprint() (game.FootprintStep, bool) {
	step := game.FootprintTokenStep(game.FootprintCreateToken, s.N, s.Template)
	step.TokenForAttacker = true
	return step, s.N > 0
}

// TheAttackingOpponentUntapsNonland is "the attacking opponent untaps all
// nonland permanents they control" (Curse of Bounty).
type TheAttackingOpponentUntapsNonland struct{}

func (TheAttackingOpponentUntapsNonland) Apply(ctx *Context) error {
	p, ok := TheAttackingOpponent(ctx)
	if !ok {
		return nil
	}
	return C17UntapAllNonlandYouControl(ctx, p)
}

func (TheAttackingOpponentUntapsNonland) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintAttackingOpponentUntapsNonland}, true
}

// CurseYouAndEachAttackingOpponentDo is CurseYouAndEachAttackingOpponent
// whose live ability is Do(mine, theirs): mine for the Curse's controller
// and theirs for the attacking opponent, both steps that declare a
// footprint, so the ability's order beside other triggers can be read.
// effect is still the two retired rows' body, and must do what mine does,
// for the player it is given.
func CurseYouAndEachAttackingOpponentDo(label, retiredMine, retiredTheirs string, effect func(ctx *Context, player uuid.UUID) error, mine, theirs Applier) []game.TriggeredAbility {
	rows := CurseYouAndEachAttackingOpponent(label, retiredMine, retiredTheirs, effect)
	rows[0].Effect = Do(mine, theirs)
	return rows
}

// CopyTheChosenToken is GapB92CopyTheChosenToken as a Do step: "create a
// token that's a copy of target creature token", the first target still
// legal as it resolves (CR 608.2b), under the item's controller
// (Octomancer's end step, #8498). Its footprint is
// game.FootprintCreateTokenCopyOfTarget, not attacking: the target was
// chosen as the trigger went on the stack (CR 603.3d), so a token another
// item makes later in the batch can't become it, and the copy reads only
// the target's copiable values.
type CopyTheChosenToken struct{}

func (CopyTheChosenToken) Apply(ctx *Context) error {
	return GapB92CopyTheChosenToken(ctx.Game, ctx.Item)
}

func (CopyTheChosenToken) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintCreateTokenCopyOfTarget, N: 1}, true
}
