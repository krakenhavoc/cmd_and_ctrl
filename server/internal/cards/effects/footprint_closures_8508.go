package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// footprint_closures_8508.go — triggered closures from #8508 (the data113
// audit) as Do steps that declare their footprints, so a batch they sit in
// with items that touch none of what they touch no longer asks for an
// order. Each does what the closure it replaces did.

// OtherAttackersGetUntilEOT is "other attacking creatures get +P/+T until
// end of turn": every attacking creature but the item's source, whoever
// controls it, locked in as the item resolves (CR 611.2c). Demolisher
// Spawn's delirium trigger.
//
// Its footprint is game.FootprintPumpOtherAttackers. A negative value has
// none: it can kill a creature, whose death the step does not describe.
type OtherAttackersGetUntilEOT struct {
	Power, Toughness int
	Label            string
}

func (s OtherAttackersGetUntilEOT) Apply(ctx *Context) error {
	return BoostUntilEOT{
		Match:     And(AttackingCreature(), OtherThan(ctx.Item.SourceCardID)),
		Power:     s.Power,
		Toughness: s.Toughness,
		Label:     s.Label,
	}.Apply(ctx)
}

func (s OtherAttackersGetUntilEOT) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintPumpOtherAttackers, N: s.Power}, s.Power >= 0 && s.Toughness >= 0 && s.Power+s.Toughness > 0
}

// TheEnteredDamagesTarget is "that creature deals damage equal to its power
// to any target", for the creature whose entering triggered the item: its
// power is read as the item resolves, or as it last existed on the
// battlefield if it has left (CR 608.2h), and a power below zero deals no
// damage. The first target still legal takes it (CR 608.2b). Pyrogoyf.
//
// Its footprint is game.FootprintSubjectDamagesTarget, and the row needs a
// declared target clause.
type TheEnteredDamagesTarget struct{}

func (TheEnteredDamagesTarget) Apply(ctx *Context) error {
	info, ok := ctx.TriggeringPermanent()
	if !ok || info.Power <= 0 {
		return nil
	}
	targets := ctx.LegalTargets()
	if len(targets) == 0 {
		return nil
	}
	return DealDamage{
		Source: ctx.Item.Trigger.Event.CardID,
		Target: targets[0].ID,
		Amount: info.Power,
	}.Apply(ctx)
}

func (TheEnteredDamagesTarget) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintSubjectDamagesTarget}, true
}

// CreateTokenCopyOfThis is "create a token that's a copy of this creature"
// in a triggered ability's effect (Copy Catchers): one token under its
// controller, a copy of the item's source as it is or as it last existed
// (CR 707.2, CR 608.2h).
type CreateTokenCopyOfThis struct{}

func (CreateTokenCopyOfThis) Apply(ctx *Context) error {
	return CreateTokenCopy{Controller: ctx.Controller(), Copy: ctx.Source(), N: 1}.Apply(ctx)
}

func (CreateTokenCopyOfThis) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintCreateTokenCopyOfSource, N: 1}, true
}
