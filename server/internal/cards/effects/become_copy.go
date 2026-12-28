package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// become_copy.go — "<permanent> becomes a copy of <object> [until end of
// turn]" (#1593, ADR 0043's amendment of 2026-09-28): a CR 707.2 copy
// effect with a duration, created by a resolving spell or ability
// (CR 611.2) on a permanent that is already on the battlefield.
//
// The engine half is server/internal/game/duration_copy.go. This file is
// the catalog-facing primitive, and the difference from EntersAsCopyOf
// (copy_effects.go) is the whole point: an entry copy is settled once as
// the permanent enters and lasts as long as it does, while this one
// lands on a permanent already in play, has a timestamp of its own, and
// ENDS — Mirage Mirror is Mirage Mirror again at cleanup, and a Clone
// that Cytoshape turned into a Hill Giant is the creature it cloned.
//
// # Amendment (2026-09-28, #1723): a third duration
//
// Every card that shipped before Shapesharer prints one of two
// durations — "until end of turn" or none at all (CR 611.2a,
// "indefinite" below) — so a bool sufficed. Shapesharer's "until your
// next turn" (CR 611.2b) is a third, and the two are easy to confuse:
// "until your next turn" ends as that turn BEGINS, "until end of
// turn" ends at the cleanup that turn already has. `CopyDuration` is
// the enum the bool would have needed a second one anyway; the zero
// value keeps every existing card's `BecomeCopy{...}` literal
// unchanged.

// CopyDuration selects how long a BecomeCopy effect lasts (CR 611.2).
// The zero value, CopyUntilEndOfTurn, is every printed card that
// states no duration of its own other than "until end of turn" —
// Cytoshape, Mirrorweave, Lazav Familiar Stranger, Mizzium
// Transreliquat's {3} line.
type CopyDuration int

const (
	// CopyUntilEndOfTurn is CR 611.2's plain "until end of turn" — the
	// zero value, so every card registered before this type existed
	// reads exactly as it did.
	CopyUntilEndOfTurn CopyDuration = iota

	// CopyIndefinite is a copy with no stated duration (CR 611.2a):
	// Unstable Shapeshifter, Lazav Dimir Mastermind, Dimir
	// Doppelganger, Mizzium Transreliquat's {1}{U}{R} line.
	CopyIndefinite

	// CopyUntilYourNextTurn is CR 611.2b's "until your next turn" —
	// Shapesharer. "Your" is the ability's controller, so Apply reads
	// it off ctx.Controller() rather than a field on this struct.
	CopyUntilYourNextTurn

	// CopyWhileOfRemainsTapped is "for as long as that creature remains
	// tapped" (ADR 0109 §3, Zygon Infiltrator): the copy lasts while Of,
	// the object copied, stays tapped on the battlefield as the same
	// object. The duration is pinned to Of, not to the permanent that
	// becomes the copy, and never starts if Of is untapped or gone.
	CopyWhileOfRemainsTapped

	// CopyWhileSourceAttached is "for as long as this Equipment remains
	// attached to it" (#5399, Assimilation Aegis): the copy lasts while
	// the ability's source stays on the battlefield as the same object,
	// attached to the one permanent that became the copy, which is still
	// the same object too (game.WhileSourceAttachedToPinned, CR 400.7).
	// It needs exactly one target, and never starts if the source is not
	// attached to it as the effect would begin (CR 611.2b). Moving the
	// Equipment ends it for good, even if it comes back later: that
	// attach is a new duration of its own.
	CopyWhileSourceAttached
	// CopyUntilNextEndStep is "until the next end step" (Niko, Light of
	// Hope): the copy ends as the next end step of any turn begins
	// (game.UntilNextEndStep), a window of its own: shorter than "until end
	// of turn" and not tied to any player's turn.
	CopyUntilNextEndStep
	// CopyUntilTurnedFaceDown is "until this creature is turned face down"
	// (S82, Vesuvan Shapeshifter): the copy ends as the one permanent that
	// became it is turned face down (game.UntilTurnedFaceDown). It needs
	// exactly one target.
	CopyUntilTurnedFaceDown
)

// BecomeCopy makes each of Targets a copy of Of.
//
// Of may be in ANY zone — Shifting Woodland and Lazav copy a card in a
// graveyard — and its copiable values are read now, as the effect
// begins (CR 707.2), and stored. The copy does not end or change when Of
// later moves.
type BecomeCopy struct {
	// Targets are the permanents that become the copy. Anything not on
	// the battlefield is skipped.
	Targets []uuid.UUID

	// Of is the object whose copiable values are taken.
	Of uuid.UUID

	// OfObject, when set, is Of as the PERMANENT the text means: "this
	// creature" (Context.SourceRef), "that creature" (Trigger.Object). It is
	// read as it is now while that object is on the battlefield and as it
	// last existed there once it has left (CR 608.2h), so a token that has
	// ceased to exist is still copied, and a Clone gives what it was copying
	// and not the Clone card in a graveyard. A text that says "card" ("a
	// copy of that card") leaves it zero: Of alone reads the card where it
	// is. With no record of the object, Of is read instead.
	OfObject game.ObjectRef

	// Values, when set, are used instead of reading Of — for a card
	// whose text says which values ("that card", read as last-known
	// information once it has moved; see Lazav).
	Values *game.PrintedValues

	// Duration is how long the copy lasts (CR 611.2). The zero value,
	// CopyUntilEndOfTurn, is every printed card of the class but the
	// three that state otherwise.
	Duration CopyDuration

	// Except is the card's "except" clause, applied to a private copy of
	// the values on their way in: SetName, AddSupertype, AddKeyword,
	// GrantAbility — the same edits EntersAsCopyOf's clause makes.
	Except func(v *game.PrintedValues)

	// Label names the effect in logs and tests.
	Label string
}

// Apply registers the copy. A copy of nothing — Of gone from every zone
// and no Values given — does nothing, which is CR 608.2b's "as much as
// possible" for an effect that has nothing to copy.
func (b BecomeCopy) Apply(ctx *Context) error {
	_, err := b.ApplyReports(ctx)
	return err
}

// ApplyReports is Apply, and says whether a copy effect really began:
// the "if you do" of "you may have Gogo become a copy of another target
// creature you control until end of turn … If you do, …" (#3774). It
// is false when there was nothing to copy, when every target had left
// the battlefield or come back as a new object (CR 400.7, #1432), and
// when the engine found no target on the battlefield to affect — all
// the cases where the copy did not happen and a rider hanging off it
// must not.
func (b BecomeCopy) ApplyReports(ctx *Context) (bool, error) {
	if b.Of == uuid.Nil {
		b.Of = b.OfObject.ID
	}
	var v game.PrintedValues
	switch {
	case b.Values != nil:
		v = b.Values.Clone()
	default:
		got, ok := b.copiedValues(ctx.Game)
		if !ok {
			return false, nil
		}
		v = got
	}
	// #1432: "this creature becomes a copy" after a flicker in response
	// names an object that no longer exists; the new one is left alone.
	targets := make([]uuid.UUID, 0, len(b.Targets))
	for _, t := range b.Targets {
		if !ctx.IsNewSourceObject(t) {
			targets = append(targets, t)
		}
	}
	if len(targets) == 0 {
		return false, nil
	}
	if b.Except != nil {
		b.Except(&v)
	}
	d, ok := copyDurationFor(ctx.Game, b.Duration, ctx.Source(), ctx.Controller(), b.Of, targets)
	if !ok {
		return false, nil // CR 611.2b: it never starts
	}
	label := b.Label
	if label == "" {
		label = "becomes a copy"
	}
	return ctx.Game.BecomeCopyForEffect(ctx.Source(), b.Of, targets, v, d, label), nil
}

// copiedValues are the copiable values (CR 707.2) of the object OfObject
// names, live or as it last existed (CR 608.2h), and otherwise of the card
// Of where it is now. False when there is nothing to read.
func (b BecomeCopy) copiedValues(g *game.Game) (game.PrintedValues, bool) {
	if b.OfObject.ID != uuid.Nil {
		if info, ok := g.PermanentForEffect(b.OfObject); ok && info.Copiable != nil {
			return info.Copiable.Clone(), true
		}
	}
	return g.CopiableValuesForEffect(b.Of)
}

// copyDurationFor is the game.Duration a BecomeCopy of kind `kind` lasts
// for: `source` and `controller` are the effect's source and its
// controller ("your" next turn), `of` is the object copied and `targets`
// the permanents that become the copy. False when the duration never
// starts (CR 611.2b): Of is not tapped on the battlefield for
// CopyWhileOfRemainsTapped; for CopyWhileSourceAttached, there is not
// exactly one target or the source is not attached to it.
//
// Caller must hold g.mu.
func copyDurationFor(g *game.Game, kind CopyDuration, source, controller, of uuid.UUID, targets []uuid.UUID) (game.Duration, bool) {
	switch kind {
	case CopyIndefinite:
		return game.IndefiniteDuration(), true
	case CopyUntilYourNextTurn:
		return g.UntilYourNextTurnDuration(controller), true
	case CopyWhileOfRemainsTapped:
		return g.ForAsLongAsPinnedTappedDuration(of)
	case CopyWhileSourceAttached:
		if len(targets) != 1 {
			return game.Duration{}, false
		}
		return g.WhileAttachedToDuration(source, targets[0])
	case CopyUntilNextEndStep:
		return g.UntilNextEndStepDuration(), true
	case CopyUntilTurnedFaceDown:
		if len(targets) != 1 {
			return game.Duration{}, false
		}
		return g.PinnedTo(game.Duration{Kind: game.UntilTurnedFaceDown}, targets[0]), true
	}
	return g.UntilEndOfTurnDuration(), true
}

// selfBecomesCopyOfTarget is the Effect of every "{cost}: this
// permanent becomes a copy of target <X> until end of turn" ability —
// Mirage Mirror, Shifting Woodland. The target clause is the ability's
// only one, and the CR 608.2b re-check has already countered the
// ability if it is illegal.
func SelfBecomesCopyOfTarget(label string) func(g *game.Game, item *game.StackItem) error {
	return SelfBecomesCopyOfTargetExcept(label, nil)
}

// selfBecomesCopyOfTargetExcept is selfBecomesCopyOfTarget with an "except"
// clause on the copied values (Impossible Man: "except his name is ...").
func SelfBecomesCopyOfTargetExcept(label string, except func(v *game.PrintedValues)) func(g *game.Game, item *game.StackItem) error {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		targets := ctx.LegalTargets()
		if len(targets) == 0 {
			return nil
		}
		// "This permanent" is the source; BecomeCopy leaves it alone if
		// it has left, or come back as a new object (#1432).
		return BecomeCopy{Targets: []uuid.UUID{ctx.Source()}, Of: targets[0].ID, Except: except, Label: label}.Apply(ctx)
	}
}
