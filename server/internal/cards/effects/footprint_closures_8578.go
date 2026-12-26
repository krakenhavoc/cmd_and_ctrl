package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// footprint_closures_8578.go — two triggered closures from #8578 (the
// trig84 audit) as Do steps that declare their footprints, so a batch
// they sit in with items that touch none of what they touch no longer
// asks for an order. Each does what the closure it replaces did.

// ThisRestrictedThisTurn is "this creature can't be blocked this turn"
// (Rapid Augmenter, after its counter): Restrictions on the item's
// source until end of turn, through RestrictUntilEOT, if the source is
// still on the battlefield.
//
// Its footprint is game.FootprintRestrictSource: a write of the source
// alone, and registering the record emits no event.
type ThisRestrictedThisTurn struct {
	Restrictions game.Restriction
	Label        string
}

func (s ThisRestrictedThisTurn) Apply(ctx *Context) error {
	src := ctx.Source()
	if s.Restrictions == 0 || !OnBattlefield(ctx.Game, src) {
		return nil
	}
	return RestrictUntilEOT{Target: src, Restrictions: s.Restrictions, Label: s.Label}.Apply(ctx)
}

func (s ThisRestrictedThisTurn) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintRestrictSource}, s.Restrictions != 0 && s.Label != ""
}

// TapChosenTargetAndFreeze is "tap target <permanent>. It doesn't untap
// during its controller's next untap step" (Junk Winder): the first card
// target still legal as the item resolves (CR 608.2b), through
// TapAndFreeze, and nothing when none is.
//
// Its footprint is game.FootprintTapTargets, and the row needs a
// declared target clause to choose it from.
type TapChosenTargetAndFreeze struct {
	Label string
}

func (s TapChosenTargetAndFreeze) Apply(ctx *Context) error {
	id, ok := B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	return TapAndFreeze{Targets: []uuid.UUID{id}, Label: s.Label}.Apply(ctx)
}

func (s TapChosenTargetAndFreeze) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintTapTargets}, s.Label != ""
}
