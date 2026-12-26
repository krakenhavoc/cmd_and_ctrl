package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// ExileAttackerReturnAtOwnersAttack is Math is for Blockers' attack row:
// "whenever a nontoken creature attacks, exile it. Return it to the
// battlefield under its owner's control tapped and attacking at the
// beginning of that player's next declare attackers step", where "it" is
// the creature the triggering EventAttack names. Once the card is really
// in exile, one delayed trigger (CR 603.7) is scheduled for the beginning
// of the declare attackers step of its owner's next turn, about that
// exiled object (CR 400.7): a card that left exile before then is not
// returned. The owner controls the return and chooses what it attacks
// (CR 508.4); it is never declared as an attacker. Its footprint is
// game.FootprintExileEventAttacker (ADR 0018's fifty-first amendment,
// #8089).
//
// The tail, the delayed body and the attack pick were the plane's own
// closures; their keys are on-disk identities and move here unchanged.
type ExileAttackerReturnAtOwnersAttack struct{}

func (ExileAttackerReturnAtOwnersAttack) Apply(ctx *Context) error {
	if ctx.Item == nil || ctx.Item.Trigger == nil {
		return nil
	}
	return ExileTarget{Target: ctx.Item.Trigger.Event.CardID, ThenTail: ctx.ItemTail(mathIsForBlockersExiled)}.Apply(ctx)
}

func (ExileAttackerReturnAtOwnersAttack) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintExileEventAttacker}, true
}

// mathIsForBlockersExiled schedules the return once the creature is in exile.
// An on-disk key: never renamed, never reused.
var mathIsForBlockersExiled = CardTail("tail/gap8-g003-math-is-for-blockers-exiled", func(ctx *Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	c, ok := ctx.Game.LookupCardForEffect(o.IDs[0])
	if !ok {
		return nil
	}
	return ScheduleDelayedTrigger{
		At:                 game.StepDeclareAttackers,
		Controller:         c.Owner,
		ControllerTurnOnly: true,
		AfterThisTurn:      true,
		Label:              "Math is for Blockers — return it to the battlefield tapped and attacking",
		Cards:              []uuid.UUID{c.InstanceID},
		Body:               mathIsForBlockersReturnBody,
		Params:             game.EffectParams{Object: game.ObjectRef{ID: c.InstanceID, Epoch: c.ObjectEpoch}},
	}.Apply(ctx)
})

// mathIsForBlockersReturnBody is the delayed trigger's resolution. An on-disk
// key: never renamed, never reused.
var mathIsForBlockersReturnBody = game.DelayedBody("gap8-g003-math-is-for-blockers/return", func(g *game.Game, item *game.StackItem, p game.EffectParams) error {
	id := p.Object.ID
	c, ok := g.LookupCardForEffect(id)
	if !ok || c.ObjectEpoch != p.Object.Epoch {
		return nil
	}
	if z := g.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneExile {
		return nil
	}
	targets := g.AttackTargetsForEffect(item.Controller)
	switch len(targets) {
	case 0:
		return mathIsForBlockersPut(g, item.Controller, id, uuid.Nil)
	case 1:
		return mathIsForBlockersPut(g, item.Controller, id, targets[0].ID)
	}
	pick := AttackPick(NewContext(g, item), "Math is for Blockers — what does it attack?", id, AttackTargetIDs(targets), mathIsForBlockersAttacks)
	pick.WithItem = true
	return pick.Apply(NewContext(g, item))
})

// mathIsForBlockersAttacks is the answer to "what does it attack?". An
// on-disk key: never renamed, never reused.
var mathIsForBlockersAttacks = OptionPickThen("option-pick/gap8-g003-math-is-for-blockers-attacks", func(ctx *Context, r game.OptionPicked) error {
	if len(r.Carry) < 2 {
		return nil
	}
	card, targets := r.Carry[0], r.Carry[1:]
	if z := ctx.Game.FindCardZoneForEffect(card); z == nil || z.Kind != game.ZoneExile {
		return nil
	}
	return mathIsForBlockersPut(ctx.Game, ctx.Controller(), card, AttackPicked(r, targets))
})

// mathIsForBlockersPut moves the card from exile, tapped and attacking
// `attacking` (uuid.Nil: not attacking), under `controller`'s control.
func mathIsForBlockersPut(g *game.Game, controller, card, attacking uuid.UUID) error {
	return g.PutOntoBattlefieldTogetherKeyedForEffect([]game.BatchEntry{{CardID: card, From: game.ZoneExile}},
		game.ZoneEntryOptions{Controller: controller, Tapped: true, Attacking: attacking}, game.KeyedTail{})
}
