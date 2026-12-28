package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f115_helpers.go — S82 GAP7 batch f115 (#6479): perpetual
// changes (seam S7-04), the Wilson bears and the Alchemy: Jumpstart 2021
// cards.

// Gap7WilsonGraveyardAbility is the second ability every Wilson of Alchemy:
// Baldur's Gate prints, "{cost}, Exile this card from your graveyard:
// Target creature you control perpetually <gains something>. Activate only
// as a sorcery." `apply` changes the chosen creature's card; the creature
// must still be a legal target as the ability resolves (CR 608.2b).
func Gap7WilsonGraveyardAbility(label, mana string, apply func(g *game.Game, id uuid.UUID) error) ActivatedAbility {
	return ActivatedAbility{
		Label:        label,
		Cost:         game.AbilityCost{Mana: mana, ExileSelf: true},
		Zones:        []game.ZoneKind{game.ZoneGraveyard},
		SorcerySpeed: true,
		Targets:      TargetCreature("target creature you control", YouControl()),
		Effect: func(g *game.Game, item *game.StackItem) error {
			ctx := NewContext(g, item)
			t, ok := ctx.ClauseTarget(0)
			if !ok || t.Kind != game.TargetCard || !ctx.IsTargetLegal(t) {
				return nil
			}
			return apply(g, t.ID)
		},
	}
}

// Gap7F115PerpetualKeyword is `apply` for "It perpetually gains <keyword>".
func Gap7F115PerpetualKeyword(keyword string) func(g *game.Game, id uuid.UUID) error {
	return func(g *game.Game, id uuid.UUID) error {
		return g.GainKeywordPerpetuallyForEffect(id, keyword)
	}
}

// BecameBlockedByACreature is "whenever this creature becomes blocked by a
// creature": the block pair names the source as the attacker and the blocker
// is a creature (Basalt Golem, Wizened Githzerai).
func BecameBlockedByACreature(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventBlock || ev.Target != source.InstanceID {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && c.IsCreature()
}

// Gap7F115BlockerPerpetuallyShrinks is Wizened Githzerai's body: the blocking
// creature's card perpetually gets -2/-0.
func Gap7F115BlockerPerpetuallyShrinks(g *game.Game, item *game.StackItem) error {
	if item.Trigger == nil || item.Trigger.Event.CardID == uuid.Nil {
		return nil
	}
	ctx := NewContext(g, item)
	if ctx.IsNewTriggerSubject(item.Trigger.Event.CardID) {
		return nil
	}
	return PerpetuallyModifyCard(ctx, item.Trigger.Event.CardID, game.ModifyPTMod(-2, 0))
}

// Gap7F115PartisanOffer is Benalish Partisan's trigger body: its owner may
// pay {1}{W}; if they do, the card returns tapped and perpetually gets
// +1/+0.
func Gap7F115PartisanOffer(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	c, ok := g.LookupCardForEffect(item.SourceCardID)
	if !ok {
		return nil
	}
	z := g.FindCardZoneForEffect(item.SourceCardID)
	if z == nil || z.Kind != game.ZoneGraveyard {
		return nil
	}
	return MayPay{
		Chooser:      item.Controller,
		Cost:         "{1}{W}",
		Question:     "Benalish Partisan — pay {1}{W} to return it to the battlefield tapped?",
		InThisStep:   true,
		Then:         gap7F115PartisanPaid,
		CarryObjects: []game.ObjectRef{{ID: item.SourceCardID, Epoch: c.ObjectEpoch}},
	}.Apply(ctx)
}

// gap7F115PartisanPaid returns the Partisan, if it is still the object that
// triggered in a graveyard, and gives it the perpetual +1/+0. An on-disk key:
// never renamed, never reused.
var gap7F115PartisanPaid = PayUnlessBranches("pay-unless/gap7-f115-benalish-partisan-return",
	func(ctx *Context, r game.PayUnlessAnswer) error {
		for _, o := range r.Objects {
			c, ok := ctx.Game.LookupCardForEffect(o.ID)
			z := ctx.Game.FindCardZoneForEffect(o.ID)
			if !ok || c.ObjectEpoch != o.Epoch || z == nil || z.Kind != game.ZoneGraveyard {
				continue
			}
			if err := (ReturnFromGraveyard{Target: o.ID, Dest: game.ZoneBattlefield, Tapped: true}).Apply(ctx); err != nil {
				return err
			}
			if err := PerpetuallyModifyCard(ctx, o.ID, game.ModifyPTMod(1, 0)); err != nil {
				return err
			}
		}
		return nil
	}, nil)
