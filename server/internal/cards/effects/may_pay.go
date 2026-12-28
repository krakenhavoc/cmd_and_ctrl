package effects

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// may_pay.go — the optional-cost-on-a-trigger primitive. Its own
// file rather than primitives.go, per the convention enters_tapped.go
// set: concurrent card batches collide on shared files.

// MayPay is "you may pay <Cost>. If you do, <effect>" — the mirror
// image of PayUnless, sharing its prompt and its payment path.
//
// Both are one dialog with two answers and a consequence hanging off
// one of them; they differ only in WHICH answer carries the
// consequence. Rhystic Study's rider happens when the payment does
// not; Hashaton's happens when it does. Modelling the second as a
// second PendingChoice kind would have duplicated the auto-tap and
// the client dialog for no rules difference.
//
// Like PayUnless this primitive only QUEUES the prompt — the calling
// effect has finished by the time the player answers, and Then's pay
// branch runs later against a Context rebuilt from the asking item. So
// anything the card does AFTER the optional cost must live inside
// Then, not after Apply returns; a statement written after Apply
// runs before the player has decided.
//
// A "Pay" the chooser cannot fund degrades to a decline (the engine
// tries pool first, then auto-taps), so the pay branch never runs
// against unpaid mana.
type MayPay struct {
	// Chooser is who may pay. Zero is the effect's controller, the only
	// form with a footprint (footprints, below).
	Chooser uuid.UUID
	Cost    string
	// LifeCost is life paid with Cost as one payment, "you may pay {1} and
	// 3 life" (#9749): both or neither (CR 118.3). A chooser who can't pay
	// it (CR 119.4, 119.8) is not asked. Register Then with
	// MayPayLifeBranches or PayUnlessBranches; the engine takes the life.
	LifeCost int
	Question string
	// InThisStep holds the table in the current step until the chooser
	// answers. Set it when the paid branch is about the step or phase in
	// progress — "after this phase, there is an additional combat phase"
	// (Hellkite Charger) — so the answer cannot arrive after that phase
	// has ended.
	InThisStep bool

	// Then is the paid branch, REGISTERED (PayUnlessBranches, #4264), and
	// Carry the plain data it is handed: the prompt holds no closure, so
	// a table waiting on the payer is a restore point. The key's pay
	// branch runs only when the mana was really paid. Required (#4253
	// retired the closure form).
	Then  game.PayUnlessElse
	Carry []uuid.UUID
	// CarryObjects are objects, with the epoch each had, the card names as
	// the offer is made (a permanent it will act on): a branch is handed
	// them as PayUnlessAnswer.Objects and can tell the object from a new
	// one the same card has become (CR 400.7).
	CarryObjects []game.ObjectRef

	// Pay is a payment that is not mana (#4566), in place of Cost: "you
	// may sacrifice an artifact or discard a card. If you do, …" is
	// EitherPayment(SacrificePayment(…), DiscardPayment(1)), one prompt
	// whose answer names the branch (ADR 0187 §5). The pay branch runs
	// once the chosen branch has been paid, and a branch the chooser
	// can't pay is never offered (CR 118.3). Zero is a mana payment of
	// Cost.
	Pay UpkeepPayment
}

func (p MayPay) Apply(ctx *Context) error {
	if p.Then.Key() == "" {
		return fmt.Errorf("%w: MayPay with no registered branches (PayUnlessBranches)", game.ErrInvalidParam)
	}
	if p.Chooser == uuid.Nil {
		p.Chooser = ctx.Controller()
	}
	if p.LifeCost != 0 && p.Pay.Action != nil {
		return fmt.Errorf("%w: MayPay's LifeCost goes with a mana Cost", game.ErrInvalidParam)
	}
	if !ctx.Game.CanPayLifeLocked(ctx.Game.PlayerByIDForEffect(p.Chooser), p.LifeCost) {
		return nil
	}
	cost, action := p.Cost, p.Pay.Action
	if action != nil {
		cost = p.Pay.Words
		// CR 118.3: a payment the chooser can make no way at all (no
		// artifact to sacrifice and no card to discard) can't be chosen,
		// so nobody is asked and "if you do" is false. The prompt would
		// otherwise offer nothing but "Don't pay".
		if !ctx.Game.PayActionCanPayForEffect(p.Chooser, action) {
			return nil
		}
	}
	// #7617: a payment whose whole reward is MayPayDrawACard's card says so.
	// The card is the controller's, so another player's prompt does not.
	draws := 0
	if p.Then == MayPayDrawACard && p.Chooser == ctx.Controller() {
		draws = 1
	}
	return ctx.Game.QueuePayUnlessPromptKeyedForEffect(game.PayUnlessKeyedPrompt{
		AcceptDraws: draws,
		Chooser:     p.Chooser, Source: ctx.Source(), Cost: cost, LifeCost: p.LifeCost, Question: p.Question, Action: action,
		Then: p.Then, Carry: append([]uuid.UUID{ctx.Controller()}, p.Carry...),
		InThisStep: p.InThisStep, MayPay: true, Asked: game.NewAskedItem(ctx.Item),
		Objects: p.CarryObjects,
	})
}

// MayPayLifeBranches registers the paid branch of a MayPay with a LifeCost.
// oldKey is the branch's key from before the life was part of the payment: a
// restore point written then holds an offer of the mana alone, so that key's
// branch takes the life itself. A new key, and not the old one with a new
// meaning, because an older binary would charge a new offer's life twice.
func MayPayLifeBranches(key, oldKey string, life int, paid func(ctx *Context, r game.PayUnlessAnswer) error) game.PayUnlessElse {
	PayUnlessBranches(oldKey, func(ctx *Context, r game.PayUnlessAnswer) error {
		if ctx.Game.PayLifeForEffect(ctx.Source(), ctx.Controller(), life) != nil {
			return nil // the mana is spent, but there is no "if you do"
		}
		return paid(ctx, r)
	}, nil)
	return PayUnlessBranches(key, paid, nil)
}

// mayPayDrawACard is "If you do, draw a card" for every may-pay whose paid
// half is only that (Dawn of Hope, Key to the City, Leaf-Crowned Visionary,
// Lifecrafter's Bestiary, Mentor of the Meek, Mind's Eye, Seer's Sundial),
// keyed (#4264): the controller rides the asking item, so a table waiting
// on the payer is a restore point.
var MayPayDrawACard = MayPayStep("pay-unless/draw-a-card", DrawCards{N: 1})

// mayPaySteps is what each MayPayStep key's paid branch does, by key.
// Written by init-time registrations only.
var mayPaySteps = map[string]Applier{}

// MayPayStep registers the paid branch "If you do, <step>" of a MayPay under
// key, an on-disk identity like every PayUnlessBranches key, and keeps the
// step, so that the branch and the footprint a row declares for it are one
// value (#8508). One step: a second would have to wait for a prompt the
// first asked.
func MayPayStep(key string, step Applier) game.PayUnlessElse {
	mayPaySteps[key] = step
	return PayUnlessBranches(key, func(ctx *Context, _ game.PayUnlessAnswer) error {
		return step.Apply(ctx)
	}, nil)
}

// footprints declares "you may pay <mana>. If you do, <step>" (#8508): the
// payment, then the step as if it was paid for. Only the controller's own
// mana payment has one, with a branch MayPayStep registered: another
// chooser, a payment that isn't mana, carried data or a held step isn't
// what the check reads.
func (p MayPay) footprints() ([]game.FootprintStep, bool) {
	step := mayPaySteps[p.Then.Key()]
	if step == nil || p.Chooser != uuid.Nil || p.Cost == "" || p.Pay.Action != nil || p.LifeCost != 0 || p.InThisStep || len(p.Carry) > 0 || len(p.CarryObjects) > 0 {
		return nil, false
	}
	paid, ok := StepFootprints(step)
	if !ok {
		return nil, false
	}
	return append([]game.FootprintStep{{Kind: game.FootprintMayPayMana, ManaCost: p.Cost}}, paid...), true
}

// SacrificeAnArtifactOrDiscard is the payment "sacrifice an artifact or
// discard a card" (#4566) — K'un-Lun Warrior, Contract Hero, Vision of
// Love — and, with nonland, "… or discard a nonland card" (Bullseye,
// Death Dealer). One either payment: the chooser names the branch, and a
// branch they can't pay (no artifact, no matching card) is not offered.
func SacrificeAnArtifactOrDiscard(nonland bool) UpkeepPayment {
	discard := DiscardPayment(1)
	if nonland {
		discard = DiscardNonlandPayment(1)
	}
	return EitherPayment(SacrificePayment(1, "artifact", "artifacts", game.PermanentQuery{Types: []string{"artifact"}}), discard)
}

// DiscardNonlandPayment is "Discard N nonland cards" as a payment
// (#4566): only a nonland card in the payer's hand can pay it.
func DiscardNonlandPayment(n int) UpkeepPayment {
	p := DiscardPayment(n)
	p.Action.Nonland = true
	p.Words = "Discard a nonland card"
	if n != 1 {
		p.Words = "Discard " + NumberWord(n) + " nonland cards"
	}
	return p
}
