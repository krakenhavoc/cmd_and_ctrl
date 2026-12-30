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
