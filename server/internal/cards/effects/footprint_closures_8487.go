package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// footprint_closures_8487.go — two triggered closures from #8487 (the
// trig74 audit) as Do steps that declare their footprints (ADR 0018's
// sixty-ninth amendment), so a batch they sit in with items that touch
// none of what they touch no longer asks for an order. Each does what the
// closure it replaces did.

// DestroyChosenTarget is "destroy target <permanent>": the first card
// target still legal as the item resolves (CR 608.2b) is destroyed, and
// nothing happens when none is (DestroyFirstLegalCardTarget). Bladegriff
// Prototype's "destroy target nonland permanent of that player's choice
// that one of your opponents controls": who chose the target doesn't
// matter here, since it was chosen as the item was put on the stack
// (CR 603.3d), before the batch resolves.
//
// Its footprint is game.FootprintDestroyTargets, and the row needs a
// declared target clause to choose it from.
type DestroyChosenTarget struct{}

func (DestroyChosenTarget) Apply(ctx *Context) error {
	return DestroyFirstLegalCardTarget(ctx.Game, ctx.Item)
}

func (DestroyChosenTarget) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintDestroyTargets}, true
}

// DamageTheEnteredPermanent is "this deals N damage to it" for the
// permanent whose entering triggered the item (Marauding Raptor's
// "whenever another creature you control enters, this creature deals 2
// damage to it"), if it is still that object on the battlefield (CR
// 400.7). Then, when set, is a per-recipient continuation told what the
// permanent took (RecipientTail), and ThenPumpsSource is all it may do:
// give the item's source +ThenPumpsSource/+0 until end of turn (the
// Raptor's "if a Dinosaur is dealt damage this way, this creature gets
// +2/+0"). A continuation that does anything else has no footprint and
// must not be written with this step.
//
// Its footprint is game.FootprintDamageSubject, then, with a
// continuation, game.FootprintPumpSource as if it runs.
type DamageTheEnteredPermanent struct {
	N               int
	Then            game.TailRef
	ThenPumpsSource int
}

func (s DamageTheEnteredPermanent) Apply(ctx *Context) error {
	item := ctx.Item
	if item == nil || item.Trigger == nil || s.N <= 0 {
		return nil
	}
	id := item.Trigger.Event.CardID
	if o := item.Trigger.Object; o != nil && o.ID == id {
		if c, ok := ctx.Game.LookupCardForEffect(id); !ok || c.ObjectEpoch != o.Epoch {
			return nil
		}
	}
	var then RecipientThen
	if s.Then.Key() != "" {
		then = ItemRecipient(item, s.Then)
	}
	return DealDamageThen(ctx, id, s.N, then)
}

func (s DamageTheEnteredPermanent) footprints() ([]game.FootprintStep, bool) {
	if s.N <= 0 || (s.Then.Key() == "") != (s.ThenPumpsSource == 0) || s.ThenPumpsSource < 0 {
		return nil, false
	}
	out := []game.FootprintStep{{Kind: game.FootprintDamageSubject, N: s.N}}
	if s.ThenPumpsSource > 0 {
		out = append(out, game.FootprintStep{Kind: game.FootprintPumpSource, N: s.ThenPumpsSource})
	}
	return out, true
}
