package cardsmi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// My Undead Horde Awakens — Ongoing Scheme (Archenemy: Nicol Bolas, GAP7 batch
// f220, seam S7-19, #6479):
//
//	"(An ongoing scheme remains face up until it's abandoned.)
//	 At the beginning of your end step, you may put target creature card from an
//	 opponent's graveyard onto the battlefield under your control.
//	 When a creature put onto the battlefield with this scheme dies, abandon this
//	 scheme."
//
// The end-step trigger targets a creature card in an opponent's graveyard as it
// goes on the stack; as it resolves the archenemy chooses whether to put it
// onto the battlefield under their control. Each creature put there this way is
// remembered by a delayed ability on that very object (a linked ability, CR
// 607.2c, with no limit on how many creatures are linked): when it leaves the
// battlefield, if it went to a graveyard (it died, CR 700.4) the scheme is
// abandoned (CR 701.33); a creature that left some other way and came back is a
// new object and is forgotten. Abandoning the scheme drops every remaining link.
//
// No simplification.
func init() {
	const name = "My Undead Horde Awakens"
	end := effects.On(game.EventBeginEndStep, effects.ByYou, name+" — you may put target creature card from an opponent's graveyard onto the battlefield under your control",
		func(g *game.Game, item *game.StackItem) error {
			ctx := effects.NewContext(g, item)
			id, ok := effects.B16FirstLegalTargetCard(ctx)
			if !ok {
				return nil
			}
			return effects.MayChoice{
				Question: name + " — put the creature card onto the battlefield under your control?",
				Then:     myUndeadHordeAnswer,
				Carry:    []uuid.UUID{id},
			}.Apply(ctx)
		})
	end.Targets = effects.TargetCardInGraveyard("target creature card from an opponent's graveyard", effects.Not(effects.YouOwn()), effects.Creature())
	// #7071: the pick is reanimated, whoever owns the graveyard.
	end.Purpose = effects.ForTargets(effects.Reanimates(0))
	effects.Register(effects.Spec{
		OracleID:     "040e7562-239c-4186-93d1-d5f448244bab",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{end},
	})
}

// myUndeadHordeAnswer is the "yes": the creature card enters under the
// archenemy's control and, if it did, is linked to the scheme by a delayed
// ability that fires when it leaves the battlefield. Keyed (#4291).
var myUndeadHordeAnswer = effects.MayYes("confirm/my-undead-horde-awakens-put", func(ctx *effects.Context, r game.ConfirmAnswer) error {
	id := effects.CarryAt(r, 0)
	if id == uuid.Nil {
		return nil
	}
	if z := ctx.Game.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneGraveyard {
		return nil
	}
	return effects.ReturnFromGraveyard{Target: id, Dest: game.ZoneBattlefield, Controller: ctx.Controller(),
		ThenTail: ctx.ItemTail(myUndeadHordeEntered)}.Apply(ctx)
})

// myUndeadHordeEntered links the creature that entered to the scheme. An
// on-disk key.
var myUndeadHordeEntered = effects.EnteredTail("my-undead-horde-awakens/entered", func(ctx *effects.Context, entered uuid.UUID, _ game.TailOutcome) error {
	c, ok := effects.BattlefieldCardForEffect(ctx.Game, entered)
	if !ok {
		return nil
	}
	forever := game.IndefiniteDuration()
	return effects.DelayedOnEvent{
		Label:      "My Undead Horde Awakens — a creature put onto the battlefield with this scheme left the battlefield",
		On:         []game.EventKind{game.EventLTB},
		Condition:  myUndeadHordeLeft,
		CondParams: game.EffectParams{Object: game.ObjectRef{ID: c.InstanceID, Epoch: c.ObjectEpoch}},
		Body:       myUndeadHordeDied,
		Duration:   &forever,
	}.Apply(ctx)
})

// myUndeadHordeLeft is the linked creature leaving the battlefield: the event
// names the object recorded in the condition's params.
var myUndeadHordeLeft = game.DelayedCondition("leaves/the-linked-creature", func(ev game.Event, _ *game.DelayedTrigger, _ *game.Game, p game.EffectParams) bool {
	return ev.Kind == game.EventLTB && ev.CardID == p.Object.ID && p.Object.ID != uuid.Nil
})

// myUndeadHordeDied abandons the scheme if the linked creature died, and drops
// the links of every other creature put onto the battlefield with it. An
// on-disk key: never renamed, never reused.
var myUndeadHordeDied = game.SimpleDelayedBody("my-undead-horde-awakens/abandon", func(g *game.Game, item *game.StackItem) error {
	if item.Trigger == nil || item.Trigger.Event.NewZone != game.ZoneGraveyard {
		return nil
	}
	if g.AbandonSchemeForEffect(item.SourceCardID) {
		g.DropDelayedTriggersFromSourceForEffect(item.SourceCardID)
	}
	return nil
})
