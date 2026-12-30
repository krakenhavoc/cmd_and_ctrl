package effects

import (
	"errors"
	"reflect"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// source_blind.go — which triggered rows are SOURCE-BLIND (#1968,
// ADR 0018's #1968 amendment): their Effect reads nothing of its stack
// item but the controller. Two Soul Wardens' triggers are then one
// effect queued twice, and the CR 603.3b order between them cannot
// change the game, so the drain does not ask for it
// (game.TriggeredAbility.SourceBlind, seatNeedsTriggerOrder).
//
// An Effect is a closure and the engine cannot see what it reads. What
// the registry CAN see is a row whose Effect is a Do of primitive
// values: Do's closure answers a probe with its steps, and each step's
// type says what it reads. So the class is: no Build, no target or
// mode clause, and an Effect that is a Do of primitives on the list in
// sourceBlindStep. Everything else keeps asking. That is the safe
// direction — a row left off the list costs a click, a row wrongly on
// it takes a real choice away.
//
// Adding a primitive to the list needs the argument the amendment makes
// for the ones there: its Apply reads only the item's controller (and
// its own constant fields), and passes the source, if at all, only as
// the attribution of the event it causes (CR 119.9's "a source causes
// [a player] to gain life"). A primitive that reads the source's
// characteristics or counters, acts on "this", deals damage from it,
// reads the trigger context or the item's Params, or carries a
// continuation closure (Scry.Then) is not source-blind.

// doStepsProbe is the item the registry hands a Do closure to ask which
// primitives it sequences. It is never a real item: the closure answers
// with doStepsReport before it touches the game, which is nil here.
var doStepsProbe = &game.StackItem{}

// doStepsReport is the probe's answer, carried as an error so Do's
// signature is unchanged.
type doStepsReport struct{ steps []Applier }

func (doStepsReport) Error() string { return "effects: Do steps probe" }

func doSteps(steps []Applier) error { return doStepsReport{steps: steps} }

// doClosurePC is the code pointer every Do closure shares. Do is marked
// noinline so an inlined copy of its closure cannot have a different
// one; if it ever did, doStepsOf would just say "not a Do" and the row
// would keep asking.
var doClosurePC = reflect.ValueOf(Do()).Pointer()

// doStepsOf returns the primitives e sequences when e is a Do closure.
// It calls e only after checking that it is one, and then only with the
// probe, which Do answers without touching the game.
func DoStepsOf(e Effect) ([]Applier, bool) {
	if e == nil || reflect.ValueOf(e).Pointer() != doClosurePC {
		return nil, false
	}
	var rep doStepsReport
	if err := e(nil, doStepsProbe); errors.As(err, &rep) {
		return rep.steps, true
	}
	return nil, false
}

// sourceBlindStep reports whether one primitive is on the source-blind
// list. Each reads the item's controller only (a zero Player or
// Controller field means "the controller"; a set one is a constant),
// and its other fields are constants:
//
//   - GainLife: the controller gains a fixed amount. The source is
//     passed on as the gain's attribution (CR 119.9) and nothing else.
//   - DrawCards, MillCards: a fixed number of cards.
//   - GetEnergy: a fixed number of energy counters.
//   - CreateToken: a fixed number of a fixed token.
//   - BecomeTheMonarch: the controller becomes the monarch.
//   - Scry, Surveil with no ThenTail: a fixed number of cards, the
//     source passed on as the prompt's and the event's attribution. A
//     tail is a registered body the registry cannot read, so it is not on
//     the list (#4253 retired the closure Then this line used to ask
//     about; the keyed tail that replaced it is read the same way).
//   - loyaltyOnEachGarruk: a loyalty counter on each Garruk the
//     controller controls (#8616).
//   - Populate with no Match and no ThenTail: a copy of a creature token
//     the controller controls, which the controller picks as it
//     resolves (#9986). The source is passed on only as the prompt's
//     and the token creation's attribution, as CreateToken passes it.
//     Two copies are one populate queued twice by one player, so either
//     order makes the same two picks from the same boards. A Match is a
//     closure the registry cannot read, and a tail is a registered body.
//   - DrainEachOpponentGainTheTotal: each opponent loses a fixed amount
//     and the controller gains the total (#10333). The source is passed
//     on only as the loss's and the gain's attribution.
//   - MayPay of the controller's own mana for a MayPayStep branch whose
//     one step is on this list (extort, #10333): the footprint form
//     (MayPay.footprints), with no other chooser, payment, life, held
//     step or carried data. The source is the offer's attribution, and
//     the mana comes from the controller's pool and permanents. Two
//     copies are one offer queued twice to one player: whichever goes
//     first, the player answers the same offer with the same mana, then
//     the same offer again, so every sequence of answers ends in the
//     same game.
func sourceBlindStep(a Applier) bool {
	switch s := a.(type) {
	case GainLife, DrawCards, MillCards, GetEnergy, CreateToken, BecomeTheMonarch, loyaltyOnEachGarruk, DrainEachOpponentGainTheTotal:
		return true
	case MayPay:
		if _, ok := s.footprints(); !ok {
			return false
		}
		step := mayPaySteps[s.Then.Key()]
		_, nested := step.(MayPay)
		return !nested && sourceBlindStep(step)
	case Scry:
		return s.ThenTail.IsZero()
	case Surveil:
		return s.ThenTail.IsZero()
	case Populate:
		return s.Player == uuid.Nil && s.Match == nil && s.ThenTail.IsZero()
	}
	return false
}

// sourceBlindRow reports whether a triggered row is source-blind: no
// Build (which could fill in Params, a payload or a label per source),
// no target or mode clause, and an Effect that is a non-empty Do of
// source-blind primitives.
func SourceBlindRow(t game.TriggeredAbility) bool {
	if t.Build != nil || t.Targets != nil || t.TargetsFrom != nil || t.Modes != nil || t.TargetsFromReadsBoard {
		return false
	}
	steps, ok := DoStepsOf(t.Effect)
	if !ok || len(steps) == 0 {
		return false
	}
	for _, s := range steps {
		if !sourceBlindStep(s) {
			return false
		}
	}
	return true
}

// classifySourceBlind sets SourceBlind on every triggered row of a
// definition, overwriting whatever the row carried: the flag is the
// registry's to set, never a card file's.
func classifySourceBlind(d *game.CardDef) {
	if d == nil {
		return
	}
	for i := range d.Triggered {
		d.Triggered[i].SourceBlind = SourceBlindRow(d.Triggered[i])
	}
}
