package cardslu

import (
	"errors"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Meandered Towershell — Enchantment — Aura {G} (Mystery Booster 2
// playtest card, S82 #5465):
//
//	Enchant creature
//	Enchanted creature has islandwalk and "Whenever this creature attacks,
//	exile it and Meandered Towershell. Return it to the battlefield under
//	your control tapped and attacking at the beginning of the declare
//	attackers step on your next turn, then return Meandered Towershell to
//	the battlefield under its owner's control attached to that creature."
//
// Meandering Towershell's trigger, granted by an Aura that goes along. The
// granted trigger knows the Aura that granted it (StackItem.GrantedBy, as
// it was when the trigger was put on the stack), so "Meandered Towershell"
// is that object: an Aura gone by then is not exiled and does not return.
// The delayed trigger returns the creature tapped and attacking a player
// or planeswalker its controller picks (CR 506.3), then the Aura from
// exile attached to the creature as the new object it is
// (game.ReturnFromExileAttachedForEffect; CR 303.4f's choice is the
// card's). A creature that does not come back leaves the Aura in exile.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4d4b4e51-2d50-4e7c-bb3a-d193c3a20a2d",
		Name:         "Meandered Towershell",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Static: []game.StaticAbility{
			effects.GrantToAttached("islandwalk"),
			effects.GrantAbilitiesToAttached(meanderedTowershellGrant),
		},
		Grants: []effects.AbilityGrant{{
			Key: meanderedTowershellGrant,
			Triggered: []game.TriggeredAbility{
				effects.WheneverThisAttacks("Meandered Towershell — exile this creature and Meandered Towershell; return them on your next turn, the creature attacking",
					func(g *game.Game, item *game.StackItem) error {
						ctx := effects.NewContext(g, item)
						// The Aura first, so the creature's exile does not
						// leave it attached to nothing for an instant.
						then := ctx.ItemTail(meanderedTowershellExiled)
						if aura := item.GrantedBy; aura != uuid.Nil && effects.OnBattlefield(g, aura) {
							if err := g.ExileCardForEffect(aura); err != nil {
								return err
							}
							then.Carry = []uuid.UUID{aura}
						}
						return effects.ExileTarget{Target: item.SourceCardID, ThenTail: then}.Apply(ctx)
					}),
			},
			Text: "Whenever this creature attacks, exile it and Meandered Towershell. Return it to the battlefield under your control tapped and attacking at the beginning of the declare attackers step on your next turn, then return Meandered Towershell to the battlefield under its owner's control attached to that creature.",
		}},
	})
}

const meanderedTowershellGrant = "meandered-towershell/attack-exile"

// meanderedTowershellExiled runs once the creature is in exile (the Aura
// that granted the trigger went first, if it was still on the
// battlefield): it schedules the return of both.
var meanderedTowershellExiled = effects.CardTail("meandered-towershell/exiled", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	creature, ok := ctx.Game.LookupCardForEffect(o.IDs[0])
	if !ok {
		return nil
	}
	params := game.EffectParams{Object: game.ObjectRef{ID: creature.InstanceID, Epoch: creature.ObjectEpoch}}
	cards := []uuid.UUID{creature.InstanceID}
	for _, aura := range o.Tail.Carry {
		if a, ok := ctx.Game.LookupCardForEffect(aura); ok {
			if z := ctx.Game.FindCardZoneForEffect(aura); z != nil && z.Kind == game.ZoneExile {
				params.Objects = []game.ObjectRef{{ID: a.InstanceID, Epoch: a.ObjectEpoch}}
				cards = append(cards, a.InstanceID)
			}
		}
	}
	return effects.ScheduleDelayedTrigger{
		At:                 game.StepDeclareAttackers,
		ControllerTurnOnly: true,
		AfterThisTurn:      true,
		Label:              "Meandered Towershell — return the creature tapped and attacking, then the Aura attached to it",
		Cards:              cards,
		Body:               meanderedTowershellReturnBody,
		Params:             params,
	}.Apply(ctx)
})

var meanderedTowershellReturnBody = game.DelayedBody("meandered-towershell/return", func(g *game.Game, item *game.StackItem, p game.EffectParams) error {
	id := p.Object.ID
	c, ok := g.LookupCardForEffect(id)
	if !ok || c.ObjectEpoch != p.Object.Epoch {
		return nil
	}
	if z := g.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneExile {
		return nil
	}
	aura := uuid.Nil
	if len(p.Objects) == 1 {
		aura = p.Objects[0].ID
	}
	targets := g.AttackTargetsForEffect(item.Controller)
	switch len(targets) {
	case 0:
		return meanderedTowershellPut(g, item, id, uuid.Nil, aura)
	case 1:
		return meanderedTowershellPut(g, item, id, targets[0].ID, aura)
	}
	options := make([]game.ChoiceOption, len(targets))
	carry := []uuid.UUID{id, aura}
	for i, t := range targets {
		options[i] = game.ChoiceOption{Label: "Attack " + effects.AttackTargetName(g, t.ID)}
		carry = append(carry, t.ID)
	}
	return effects.PickOption{
		Question: "Meandered Towershell — what does the creature attack?",
		Options:  options,
		ThenKey:  meanderedTowershellAttacks,
		WithItem: true,
		Carry:    carry,
	}.Apply(effects.NewContext(g, item))
})

var meanderedTowershellAttacks = effects.OptionPickThen("option-pick/meandered-towershell-attacks", func(ctx *effects.Context, r game.OptionPicked) error {
	if len(r.Carry) < 3 {
		return nil
	}
	card, aura, targets := r.Carry[0], r.Carry[1], r.Carry[2:]
	index := r.Index
	if index < 0 || index >= len(targets) {
		index = 0
	}
	if z := ctx.Game.FindCardZoneForEffect(card); z == nil || z.Kind != game.ZoneExile {
		return nil
	}
	return meanderedTowershellPut(ctx.Game, ctx.Item, card, targets[index], aura)
})

// meanderedTowershellPut returns the creature tapped and attacking under
// the trigger's controller, then (in the entry's tail, with its new ID)
// the Aura attached to it.
func meanderedTowershellPut(g *game.Game, item *game.StackItem, card, attacking, aura uuid.UUID) error {
	then := game.KeyedTail{}
	if aura != uuid.Nil && item != nil {
		then = effects.NewContext(g, item).ItemTail(meanderedTowershellAttach)
		then.Carry = []uuid.UUID{aura}
	}
	return g.PutOntoBattlefieldTogetherKeyedForEffect([]game.BatchEntry{{CardID: card, From: game.ZoneExile}},
		game.ZoneEntryOptions{Controller: item.Controller, Tapped: true, Attacking: attacking}, then)
}

// meanderedTowershellAttach returns the Aura from exile, under its owner's
// control, attached to the creature that came back.
var meanderedTowershellAttach = effects.CardTail("meandered-towershell/attach", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 || len(o.Tail.Carry) == 0 {
		return nil
	}
	aura := o.Tail.Carry[0]
	if z := ctx.Game.FindCardZoneForEffect(aura); z == nil || z.Kind != game.ZoneExile {
		return nil
	}
	_, err := ctx.Game.ReturnFromExileAttachedForEffect(aura, uuid.Nil, game.TargetRef{Kind: game.TargetCard, ID: o.IDs[0]})
	if errors.Is(err, game.ErrCardNotFound) {
		return nil
	}
	return err
})
