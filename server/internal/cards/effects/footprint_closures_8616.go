package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// footprint_closures_8616.go — two cast triggers written as Do steps, so
// the trigger-order check can read them (#8616, ADR 0018).

// CounterOffThis is "remove N <kind> counters from this permanent" in a
// triggered ability's effect (Arixmethes, Slumbering Isle): the item's
// source, only while it is still the object that triggered and still on
// the battlefield, and no more counters than it has.
type CounterOffThis struct {
	Kind string
	N    int
}

func (s CounterOffThis) Apply(ctx *Context) error {
	if !B09SourceStillOnBattlefield(ctx.Game, ctx.Item) {
		return nil
	}
	c, ok := ctx.Game.LookupCardForEffect(ctx.Source())
	n := min(s.N, c.Counters[s.Kind])
	if !ok || n <= 0 {
		return nil
	}
	return AddCounter{Target: ctx.Source(), Kind: s.Kind, N: -n}.Apply(ctx)
}

func (s CounterOffThis) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintRemoveCounterFromSource, N: s.N, Counter: s.Kind}, s.N > 0 && s.Kind != ""
}

// CopyTriggeringSpell is "copy that spell, except the copy is a Size/Size
// <Subtype> creature in addition to its other types" on a "whenever you
// cast an artifact or creature spell" row (Salinae, the Ocean Mother). The
// spell is copied from last-known information if it has left the stack
// (CR 608.2h).
type CopyTriggeringSpell struct {
	Size    int
	Subtype string
}

func (s CopyTriggeringSpell) Apply(ctx *Context) error {
	return CopySpell{
		StackID:       ctx.Trigger().Event.CardID,
		FromLastKnown: true,
		Except: func(v *game.PrintedValues) {
			v.SetPowerToughness(s.Size, s.Size)
			v.AddCardType("Creature")
			v.AddSubtype(s.Subtype)
		},
	}.Apply(ctx)
}

func (s CopyTriggeringSpell) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintCopyTriggeringSpell, N: s.Size, Subtype: s.Subtype}, s.Size > 0 && s.Subtype != ""
}
