package cardsst

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Storybook Ride — Artifact — Attraction (Unfinity):
//
//	"Visit — Exile the top X cards of your library, where X is the
//	 number of Attractions you've visited this turn (including this
//	 one). You may play those cards this turn. At the beginning of the
//	 next end step, if any of those cards remain exiled, put them on the
//	 bottom of your library in any order."
//
// X is read as the ability resolves (CR 608.2b): each Attraction once, the
// visit being resolved included (AttractionsVisitedThisTurn). The cards
// are an ordinary impulse exile (ExileTopWithPermission's plain play
// grant), and once the last of them has landed in exile the tail schedules
// the end-step trigger over the cards as the objects they now are (CR
// 400.7): one that was played, or has left exile, is not put back, and the
// rest go to the bottom in the order the player chooses.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "53032819-917e-4777-b37f-7cc1ac196940",
		Name:         "Storybook Ride",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Visit("Storybook Ride", storybookRideVisit),
		},
	})
}

// storybookRideVisit exiles the top X cards with the play grant; the tail
// schedules the end-step trigger over what landed.
func storybookRideVisit(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	x := effects.AttractionsVisitedThisTurn(g, item.Controller)
	if x <= 0 {
		return nil
	}
	e := effects.ExileTopWithPermission{From: item.Controller, GrantTo: item.Controller, N: x}
	return g.ExileTopWithPermissionKeyedForEffect(item.Controller, item.Controller, x, e.Permission(), ctx.ItemTail(storybookRideExiled))
}

// storybookRideExiled is the visit once the cards are in exile: the
// end-step trigger over them. An on-disk key.
var storybookRideExiled = effects.CardTail("tail/s82-old-f018-storybook-ride-exiled", func(ctx *effects.Context, o game.TailOutcome) error {
	var objs []game.ObjectRef
	for _, id := range o.IDs {
		if c, ok := ctx.Game.LookupCardForEffect(id); ok {
			objs = append(objs, game.ObjectRef{ID: id, Epoch: c.ObjectEpoch})
		}
	}
	if len(objs) == 0 {
		return nil
	}
	return effects.ScheduleDelayedTrigger{
		Label:  "Storybook Ride — put the cards still exiled on the bottom of your library in any order",
		Body:   storybookRideBottomBody,
		Params: game.EffectParams{Objects: objs},
	}.Apply(ctx)
})

// storybookRideBottomBody is "if any of those cards remain exiled, put
// them on the bottom of your library in any order". An on-disk key.
var storybookRideBottomBody = game.DelayedBody("storybook-ride/bottom-remaining", func(g *game.Game, item *game.StackItem, p game.EffectParams) error {
	var ids []uuid.UUID
	for _, o := range p.Objects {
		c, ok := g.LookupCardForEffect(o.ID)
		if !ok || c.ObjectEpoch != o.Epoch {
			continue
		}
		if z := g.FindCardZoneForEffect(o.ID); z == nil || z.Kind != game.ZoneExile {
			continue
		}
		ids = append(ids, o.ID)
	}
	if len(ids) == 0 {
		return nil
	}
	return effects.PutInLibraryInAnyOrder{
		Cards:     ids,
		From:      game.ZoneExile,
		Placement: game.LibraryPlaceBottom,
		Label:     "Storybook Ride — put the cards on the bottom of your library in any order",
	}.Apply(effects.NewContext(g, item))
})
