package cardsmi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Myra the Magnificent — Legendary Creature — Human Performer {2}{U}{R}, 2/4
// (Unfinity):
//
//	"Whenever you cast an instant or sorcery spell from your hand, open an
//	 Attraction.
//	 {X}, {T}: Exile target instant or sorcery card with mana value X from
//	 your graveyard and choose an Attraction you control that doesn't have a
//	 midway counter on it. Put a midway counter on it. For as long as that
//	 Attraction is on the battlefield, whenever you visit it, copy the
//	 exiled card. You may cast the copy without paying its mana cost."
//
// The activated ability exiles the target, asks which Attraction (one
// without a midway counter, chosen, not targeted), puts the midway counter
// on it and creates a repeating CR 603.7b delayed trigger with a stated
// duration (S9-14): it watches the Attraction's visits (CR 701.52a) and
// lasts for as long as that Attraction is on the battlefield as the object
// it was (pinned; CR 400.7). Each visit copies the exiled card, if it is
// still in exile, and offers the copy to cast without paying its mana cost
// (CR 707.12). With no Attraction to choose, the card is still exiled and
// nothing else happens.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4f0c3154-1917-4bb5-9ba2-446943a88808",
		Name:         "Myra the Magnificent",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, effects.YouCastFromYourHand(effects.Or(effects.Instant(), effects.Sorcery())),
				"Myra the Magnificent — open an Attraction", effects.Do(effects.OpenAttractions{N: 1})),
		},
		Activated: []effects.ActivatedAbility{{
			Label: "{X}, {T}: Exile target instant or sorcery card with mana value X from your graveyard and choose an Attraction you control that doesn't have a midway counter on it. Put a midway counter on it. For as long as that Attraction is on the battlefield, whenever you visit it, copy the exiled card. You may cast the copy without paying its mana cost.",
			Cost:  effects.Plus(effects.ManaCost("{X}"), effects.TapCost()),
			Targets: effects.TargetCardInGraveyard("target instant or sorcery card with mana value X from your graveyard",
				effects.YouOwn(), effects.Or(effects.Instant(), effects.Sorcery())).WithManaValueEqualsX(),
			Effect: myraExile,
		}},
	})
}

const myraMidwayCounter = "midway"

func myraExile(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	ids := effects.LegalTargetCardIDs(ctx)
	if len(ids) == 0 {
		return nil
	}
	if err := (effects.ExileTarget{Target: ids[0]}).Apply(ctx); err != nil {
		return err
	}
	z := g.FindCardZoneForEffect(ids[0])
	if z == nil || z.Kind != game.ZoneExile {
		return nil
	}
	return effects.ChoosePermanents{
		Question:   "Myra the Magnificent — choose an Attraction you control without a midway counter",
		Candidates: myraAttractions,
		Keyed:      myraChosen,
		Carry:      []uuid.UUID{ids[0]},
	}.Apply(ctx)
}

// myraAttractions is every Attraction `of` controls with no midway counter:
// exactly one is chosen when there is one.
func myraAttractions(g *game.Game, of uuid.UUID) ([]uuid.UUID, int, int) {
	var out []uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Controller == of && game.IsAttraction(c) && c.Counters[myraMidwayCounter] == 0 {
			out = append(out, c.InstanceID)
		}
	}
	if len(out) == 0 {
		return nil, 0, 0
	}
	return out, 1, 1
}

// myraChosen puts the midway counter on the chosen Attraction and creates
// the visit trigger, pinned to that Attraction. An on-disk key: never
// renamed, never reused.
var myraChosen = effects.RegisterPermanentsPick("prompt-run/myra-the-magnificent-attraction", effects.PermanentsDef{
	ThenRun: func(ctx *effects.Context, picked game.PromptedPicks, r game.RunDone) error {
		chosen := picked.Cards()
		if len(chosen) == 0 || len(r.Carry) == 0 {
			return nil
		}
		attraction, exiled := chosen[0], r.Carry[0]
		g := ctx.Game
		if err := g.AddCounterByForEffect(ctx.Controller(), attraction, myraMidwayCounter, 1); err != nil {
			return err
		}
		ref, ok := g.PermanentRefForEffect(attraction)
		if !ok {
			return nil
		}
		d := g.PinnedTo(game.IndefiniteDuration(), attraction)
		g.ScheduleDelayedTriggerForEffect(game.DelayedTrigger{
			Controller:   ctx.Controller(),
			SourceCardID: ctx.Source(),
			Label:        "Myra the Magnificent — copy the exiled card; you may cast the copy without paying its mana cost",
			On:           []game.EventKind{game.EventVisitAttraction},
			Condition:    myraVisited,
			CondParams:   game.EffectParams{Object: game.ObjectRef{ID: ref.ID, Epoch: ref.Epoch}},
			Cards:        []uuid.UUID{exiled},
			Body:         myraCopyAndCast,
			Repeats:      true,
			Duration:     &d,
		})
		return nil
	},
})

// myraVisited is "whenever you visit it": the visited Attraction is the
// pinned object, still on the battlefield as that object, and its visitor
// is the trigger's controller.
var myraVisited = game.DelayedCondition("myra-the-magnificent/visited", func(ev game.Event, dt *game.DelayedTrigger, g *game.Game, p game.EffectParams) bool {
	if ev.Kind != game.EventVisitAttraction || ev.CardID != p.Object.ID || ev.Actor != dt.Controller {
		return false
	}
	ref, ok := g.PermanentRefForEffect(ev.CardID)
	return ok && ref.Epoch == p.Object.Epoch
})

// myraCopyAndCast copies the exiled card, if it is still in exile, and
// offers the copy to cast without paying its mana cost.
var myraCopyAndCast = game.SimpleDelayedBody("myra-the-magnificent/copy-and-cast", func(g *game.Game, item *game.StackItem) error {
	var exiled uuid.UUID
	for _, t := range item.Targets {
		if t.Kind == game.TargetCard {
			exiled = t.ID
			break
		}
	}
	if z := g.FindCardZoneForEffect(exiled); exiled == uuid.Nil || z == nil || z.Kind != game.ZoneExile {
		return nil
	}
	return effects.CopyAndCast{Cards: []uuid.UUID{exiled}, Free: true}.Apply(effects.NewContext(g, item))
})
