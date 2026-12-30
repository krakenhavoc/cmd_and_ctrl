package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// footprint_closures_trig178.go — closures #9992 section 2 left asking
// where the trigger order can't matter, as Do steps that declare their
// footprints. Each does what the closure it replaces did.

// DamageTheEnteringCreaturesController is "this creature deals N damage
// to that creature's controller", on an entry trigger (Rampaging
// Ferocidon). The player is the entering object's controller as it
// entered, read off the trigger's snapshot, so a creature that leaves or
// changes hands in response still costs the player who controlled it as
// it entered. Nothing when the trigger has no snapshot.
type DamageTheEnteringCreaturesController struct{ N int }

func (s DamageTheEnteringCreaturesController) Apply(ctx *Context) error {
	obj := ctx.Trigger().Object
	if s.N <= 0 || obj == nil || obj.Controller == uuid.Nil || ctx.Item == nil {
		return nil
	}
	return DealDamage{Source: ctx.Item.SourceCardID, Target: obj.Controller, Amount: s.N}.Apply(ctx)
}

// Footprint declares game.FootprintDamageSubjectController (#9992).
func (s DamageTheEnteringCreaturesController) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintDamageSubjectController, N: s.N}, s.N > 0
}

// CreateTokenAttackingEachOpponent is "for each opponent, create a <token>
// that's tapped and attacking that player" (Ainok Strike Leader): one
// token per opponent still in the game, created by the item's controller,
// each tapped and attacking its opponent. The tokens weren't declared as
// attackers (CR 508.4).
type CreateTokenAttackingEachOpponent struct{ Template game.Card }

func (s CreateTokenAttackingEachOpponent) Apply(ctx *Context) error {
	if ctx.Item == nil {
		return nil
	}
	for _, opp := range ctx.Opponents() {
		tmpl := s.Template
		tmpl.Tapped = true
		tmpl.AttackingTarget = opp
		if err := (CreateToken{Controller: ctx.Item.Controller, Template: tmpl, N: 1}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
}

// Footprint declares a game.FootprintCreateToken with
// TokenAttackingEachOpponent (#9992).
func (s CreateTokenAttackingEachOpponent) Footprint() (game.FootprintStep, bool) {
	tmpl := s.Template
	tmpl.Tapped = true
	step := game.FootprintTokenStep(game.FootprintCreateToken, 1, tmpl)
	step.TokenAttackingEachOpponent = true
	return step, true
}
