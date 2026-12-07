package cardslu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Math is for Blockers (Plane) — Plane — Secret Lair (Secret Lair planes, S82
// gap8 g003, #6479):
//
//	"Whenever a nontoken creature attacks, exile it. Return it to the battlefield
//	 under its owner's control tapped and attacking at the beginning of that
//	 player's next declare attackers step.
//	 Whenever chaos ensues, goad target creature. (Until your next turn, it
//	 attacks each combat if able and attacks a player other than you if able.)"
//
// A plane (ADR 0216 slice 4); "you" is the planar controller. The attack
// trigger fires once per nontoken creature declared as an attacker, whoever
// attacks. It exiles the creature (it leaves combat with it) and, once it is
// really in exile, schedules a delayed trigger (CR 603.7) for the beginning of
// the declare attackers step of its OWNER's next turn ("that player" is the
// owner, the last player named), about that exiled object (CR 400.7): a creature
// that left exile before then is not returned. Meandering Towershell's return:
// the owner controls it and chooses what it attacks (CR 508.4), it is never
// declared as an attacker, so it triggers no attack trigger (this plane's
// included), and with nothing to attack it enters tapped, not attacking
// (CR 508.4a). Planeswalking away from the plane changes nothing about a
// return already scheduled. The chaos ability goads the target for the planar
// controller.
//
// No simplification.
func init() {
	const name = "Math is for Blockers (Plane)"
	effects.Register(effects.Spec{
		OracleID:     "22463f1b-4331-4200-bf11-49a5a2cdc9b3",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventAttack, func(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
				if ev.Kind != game.EventAttack || ev.CardID == uuid.Nil {
					return false
				}
				c, ok := g.LookupCardForEffect(ev.CardID)
				return ok && c.IsCreature() && !c.IsToken()
			}, name+" — exile it; return it to the battlefield under its owner's control tapped and attacking at the beginning of its owner's next declare attackers step",
				func(g *game.Game, item *game.StackItem) error {
					if item.Trigger == nil {
						return nil
					}
					ctx := effects.NewContext(g, item)
					return effects.ExileTarget{Target: item.Trigger.Event.CardID, ThenTail: ctx.ItemTail(mathIsForBlockersExiled)}.Apply(ctx)
				}),
			effects.Targeting(effects.WheneverChaosEnsues(name+" — goad target creature",
				func(g *game.Game, item *game.StackItem) error {
					id, ok := effects.B16FirstLegalTargetCard(effects.NewContext(g, item))
					if !ok {
						return nil
					}
					effects.B33Goad(g, id, item.Controller)
					return nil
				}), effects.TargetCreature("target creature")),
		},
	})
}

// mathIsForBlockersExiled schedules the return once the creature is in exile.
// An on-disk key: never renamed, never reused.
var mathIsForBlockersExiled = effects.CardTail("tail/gap8-g003-math-is-for-blockers-exiled", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	c, ok := ctx.Game.LookupCardForEffect(o.IDs[0])
	if !ok {
		return nil
	}
	return effects.ScheduleDelayedTrigger{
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
	options := make([]game.ChoiceOption, len(targets))
	carry := []uuid.UUID{id}
	for i, t := range targets {
		options[i] = game.ChoiceOption{Label: "Attack " + effects.AttackTargetName(g, t.ID)}
		carry = append(carry, t.ID)
	}
	return effects.PickOption{
		Question: "Math is for Blockers — what does it attack?",
		Options:  options,
		ThenKey:  mathIsForBlockersAttacks,
		WithItem: true,
		Carry:    carry,
	}.Apply(effects.NewContext(g, item))
})

// mathIsForBlockersAttacks is the answer to "what does it attack?". An
// on-disk key: never renamed, never reused.
var mathIsForBlockersAttacks = effects.OptionPickThen("option-pick/gap8-g003-math-is-for-blockers-attacks", func(ctx *effects.Context, r game.OptionPicked) error {
	if len(r.Carry) < 2 {
		return nil
	}
	card, targets := r.Carry[0], r.Carry[1:]
	index := r.Index
	if index < 0 || index >= len(targets) {
		index = 0
	}
	if z := ctx.Game.FindCardZoneForEffect(card); z == nil || z.Kind != game.ZoneExile {
		return nil
	}
	return mathIsForBlockersPut(ctx.Game, ctx.Controller(), card, targets[index])
})

// mathIsForBlockersPut moves the card from exile, tapped and attacking
// `attacking` (uuid.Nil: not attacking), under `controller`'s control.
func mathIsForBlockersPut(g *game.Game, controller, card, attacking uuid.UUID) error {
	return g.PutOntoBattlefieldTogetherKeyedForEffect([]game.BatchEntry{{CardID: card, From: game.ZoneExile}},
		game.ZoneEntryOptions{Controller: controller, Tapped: true, Attacking: attacking}, game.KeyedTail{})
}
