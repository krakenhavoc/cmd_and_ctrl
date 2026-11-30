package cardsd

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dermotaxi — Artifact — Vehicle {2}, 0/0 (Modern Horizons 2, S82 OLD
// batch 039, #5501, seam #5458):
//
//	"Imprint — As this Vehicle enters, exile a creature card from a
//	 graveyard.
//	 Tap two untapped creatures you control: Until end of turn, this
//	 Vehicle becomes a copy of the exiled card, except it's a Vehicle
//	 artifact in addition to its other types."
//
// The imprint is Mimeoplasm, Revered One's as-enters exile (Spec.AsEnters,
// CR 614.12), over the creature cards in EVERY graveyard ("a graveyard"
// is any player's): a choose-cards prompt of exactly one card, re-checked against all the
// graveyards at once (ChooseCardsPrompt.AnyOwner). It is not a "may": with
// a creature card in any graveyard one is exiled. The card is exiled LINKED
// to this object (ExileLinkedForEffect, CR 406.6, 607.2a), so "the exiled card" is
// the card exiled with this object, and a Dermotaxi that left and came back
// is a new object with nothing exiled (CR 400.7).
//
// The ability is Mirror of the Forebears's until-end-of-turn duration copy
// (CR 707.2, 611.2), of a card in exile, read as the ability resolves; the
// except clause adds the Artifact card type and the Vehicle subtype to the
// copied values (CR 707.9b). With nothing exiled the ability does nothing.
// The cost is Root-Kin Ally's "tap two untapped creatures you control"
// (TapOthers), which is not crew (CR 702.122a): this Vehicle never becomes
// crewed by it.
//
// No simplification.
const dermotaxiTapTwo = "Tap two untapped creatures you control"

func init() {
	effects.Register(effects.Spec{
		OracleID:     "b065ef1d-5cba-41f2-a4b4-a6ae479323d3",
		Name:         "Dermotaxi",
		Completeness: effects.CompletenessFull,
		AsEnters:     dermotaxiImprintAsEnters,
		Activated: []effects.ActivatedAbility{{
			// It becomes a creature until end of turn (ADR 0142).
			Purpose: game.Purpose{Answers: game.AnswerAnimate},
			Label:   "Tap two untapped creatures you control: Until end of turn, this Vehicle becomes a copy of the exiled card, except it's a Vehicle artifact in addition to its other types.",
			Cost: game.AbilityCost{TapOthers: &game.TapOthersCost{
				Count:  2,
				Filter: effects.TargetPermanent(dermotaxiTapTwo, effects.Creature()),
				Label:  dermotaxiTapTwo,
			}},
			Effect: dermotaxiBecomesCopy,
		}},
	})
}

// dermotaxiImprintAsEnters queues "exile a creature card from a graveyard"
// for the controller, over every player's graveyard; with no creature card
// in any graveyard there is nothing to exile and nothing to ask.
func dermotaxiImprintAsEnters(card *game.Card, ctx *effects.Context) error {
	var candidates []uuid.UUID
	for _, p := range ctx.Game.Seats {
		if p == nil || p.Graveyard == nil {
			continue
		}
		for _, c := range p.Graveyard.Cards {
			if c.IsCreature() {
				candidates = append(candidates, c.InstanceID)
			}
		}
	}
	if len(candidates) == 0 {
		return nil
	}
	ctx.Game.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  card.Controller,
		Source:   card.InstanceID,
		Question: "Dermotaxi — exile a creature card from a graveyard",
		Cards:    candidates,
		Min:      1,
		Max:      1,
		ThenKey:  dermotaxiImprinted,
		LiveZone: game.ZoneGraveyard,
		AnyOwner: true,
	})
	return nil
}

// dermotaxiImprinted is the keyed answer: the card named is exiled linked
// to the Vehicle, when it is still in a graveyard and the Vehicle is still
// the object that asked. An on-disk key: never renamed, never reused.
var dermotaxiImprinted = game.RegisterChooseCardsThen("choose-cards/dermotaxi-imprint", func(g *game.Game, r game.CardsChosen) error {
	ref, ok := g.PermanentRefForEffect(r.Source)
	if !ok || len(r.Picked) != 1 {
		return nil
	}
	if z := g.FindCardZoneForEffect(r.Picked[0]); z == nil || z.Kind != game.ZoneGraveyard {
		return nil
	}
	return g.ExileLinkedForEffect(ref, r.Picked[0])
})

// dermotaxiBecomesCopy is the ability's effect: this Vehicle becomes a copy
// of the card exiled with it until end of turn, a Vehicle artifact as well.
func dermotaxiBecomesCopy(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	ref, ok := ctx.SourceRef()
	if !ok {
		return nil
	}
	exiled := g.ExiledWithForEffect(game.PermissionCardRef(ref))
	if len(exiled) == 0 {
		return nil
	}
	return effects.BecomeCopy{
		Targets: []uuid.UUID{ref.ID},
		Of:      exiled[len(exiled)-1].InstanceID,
		Except: func(v *game.PrintedValues) {
			v.AddCardType("Artifact")
			v.AddSubtype("Vehicle")
		},
		Label: "Dermotaxi — becomes a copy until end of turn",
	}.Apply(ctx)
}
