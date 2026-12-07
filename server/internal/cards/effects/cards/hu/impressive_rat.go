package cardshu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Impressive Rat — Creature — Rat {2}{B}, 3/2 (Unknown Event playtest, S82
// GAP8 g047, S8-29, #6479):
//
//	"When Impressive Rat dies, put a hole counter on target land you don't
//	 control. Whenever that land becomes tapped, you investigate. (The land
//	 continues to intrigue.)"
//
// The second sentence is a delayed triggered ability the dies trigger
// creates as it resolves (CR 603.7a), controlled by the Rat's controller
// (CR 603.7d) and with no end: it is about that land as the object it is
// then (its CR 400.7 epoch), so it fires each time that land becomes tapped,
// however it is tapped, long after the Rat is gone, and never for the land
// once it has left and come back (CR 603.7c). It is not tied to the hole
// counter: removing the counter does not end it. A target that is no longer
// legal as the dies trigger resolves gets neither the counter nor the watch
// (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "122cecff-4503-4f3f-a242-9078ebcd913f",
		Name:         "Impressive Rat",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisDies("Impressive Rat — put a hole counter on target land you don't control; whenever that land becomes tapped, you investigate",
				impressiveRatDies),
				effects.TargetPermanent("target land you don't control", effects.Land(), effects.OpponentControls())),
		},
	})
}

var (
	// impressiveRatLandTapped is "whenever that land becomes tapped": the
	// watched land, as the same object, tapped. An on-disk key: never
	// renamed, never reused.
	impressiveRatLandTapped = game.DelayedEachCondition("tap/impressive-rat-that-land",
		func(ev game.Event, _ *game.DelayedTrigger, g *game.Game, p game.EffectParams) []uuid.UUID {
			if ev.Kind != game.EventTapCard || p.Object.ID == uuid.Nil || ev.CardID != p.Object.ID {
				return nil
			}
			ref, ok := g.PermanentRefForEffect(ev.CardID)
			if !ok || ref.Epoch != p.Object.Epoch {
				return nil
			}
			return []uuid.UUID{ev.CardID}
		})

	// impressiveRatInvestigate is "you investigate". An on-disk key: never
	// renamed, never reused.
	impressiveRatInvestigate = game.SimpleDelayedBody("investigate/impressive-rat", func(g *game.Game, item *game.StackItem) error {
		return effects.Investigate{N: 1}.Apply(effects.NewContext(g, item))
	})
)

func impressiveRatDies(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	t, ok := effects.B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	land, ok := effects.BattlefieldCardForEffect(g, t)
	if !ok {
		return nil
	}
	if err := (effects.AddCounter{Target: t, Kind: "hole", N: 1}).Apply(ctx); err != nil {
		return err
	}
	until := game.IndefiniteDuration()
	g.ScheduleDelayedTriggerForEffect(game.DelayedTrigger{
		Controller:   ctx.Controller(),
		SourceCardID: ctx.Source(),
		Label:        "Impressive Rat — whenever that land becomes tapped, you investigate",
		On:           []game.EventKind{game.EventTapCard},
		Condition:    impressiveRatLandTapped,
		CondParams:   game.EffectParams{Object: game.ObjectRef{ID: t, Epoch: land.ObjectEpoch}},
		Body:         impressiveRatInvestigate,
		Repeats:      true,
		Duration:     &until,
	})
	return nil
}
