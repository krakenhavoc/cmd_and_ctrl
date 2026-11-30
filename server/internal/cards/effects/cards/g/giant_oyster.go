package cardsg

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Giant Oyster — Creature — Oyster {2}{U}{U}, 0/3 (Homelands, S82 OLD
// batch 822, #5635):
//
//	"You may choose not to untap this creature during your untap step.
//	 {T}: For as long as this creature remains tapped, target tapped
//	 creature doesn't untap during its controller's untap step, and at the
//	 beginning of each of your draw steps, put a -1/-1 counter on that
//	 creature. When this creature leaves the battlefield or becomes
//	 untapped, remove all -1/-1 counters from the creature."
//
// The opt-out is Rust Tick's (MayChooseNotToUntapSelf). The ability's
// three parts, all made as it resolves (CR 603.7a for the two delayed
// triggers):
//
//   - the untap hold on the target for as long as the Oyster remains
//     tapped (ADR 0109 §3, DurationWhileThisRemainsTapped), which never
//     starts if the Oyster untapped after activation (CR 611.2b);
//   - a step delayed trigger at each of its controller's draw steps with
//     that same duration, pinned to the target (a delayed trigger with a
//     stated duration triggers every time, CR 603.7b), which ends the
//     moment the Oyster untaps or leaves, or the creature does
//     (DelayedTrigger.forAsLongAsEndedLocked);
//   - "When this creature leaves the battlefield or becomes untapped": a
//     one-shot event delayed trigger about the Oyster as the object it is
//     now (CR 400.7), which removes every -1/-1 counter from the creature,
//     whoever put them there, if it is still the same object.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "062b4d84-5ba3-417b-b8e1-65afce7b05e3",
		Name:         "Giant Oyster",
		Completeness: effects.CompletenessFull,
		UntapOptOuts: []game.UntapOptOut{
			effects.MayChooseNotToUntapSelf("Giant Oyster — you may choose not to untap this creature"),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: For as long as this creature remains tapped, target tapped creature doesn't untap during its controller's untap step, and at the beginning of each of your draw steps, put a -1/-1 counter on that creature. When this creature leaves the battlefield or becomes untapped, remove all -1/-1 counters from the creature.",
			Cost:    effects.TapCost(),
			Targets: effects.TargetCreature("target tapped creature", effects.TappedPermanent()),
			Effect:  giantOysterResolve,
		}},
	})
}

var (
	// giantOysterDrawStepCounter is "at the beginning of each of your draw
	// steps, put a -1/-1 counter on that creature".
	giantOysterDrawStepCounter = game.DelayedBody("giant-oyster/draw-step-minus-counter", effects.SimpleBody(giantOysterPutCounter))

	// giantOysterRemoveCounters is "remove all -1/-1 counters from the
	// creature".
	giantOysterRemoveCounters = game.DelayedBody("giant-oyster/remove-minus-counters", effects.SimpleBody(giantOysterClear))

	// giantOysterLeftOrUntapped is "when this creature leaves the
	// battlefield or becomes untapped": the Oyster CondParams.Object names,
	// as that object.
	giantOysterLeftOrUntapped = game.DelayedCondition("untap-or-ltb/giant-oyster", giantOysterLeftOrUntappedMatch)
)

func giantOysterResolve(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	target := effects.FirstLegalBattlefieldTarget(ctx)
	if target == uuid.Nil {
		return nil
	}
	creature, ok := effects.BattlefieldCardForEffect(g, target)
	if !ok {
		return nil
	}
	creatureRef := game.ObjectRef{ID: target, Epoch: creature.ObjectEpoch}
	if d, ok := effects.DurationWhileThisRemainsTapped(ctx); ok {
		if err := (effects.DoesntUntapWhile{Targets: []uuid.UUID{target}, Duration: d}).Apply(ctx); err != nil {
			return err
		}
		pinned := g.PinnedTo(d, target)
		g.ScheduleDelayedTriggerForEffect(game.DelayedTrigger{
			Controller:         ctx.Controller(),
			SourceCardID:       ctx.Source(),
			Label:              "Giant Oyster — put a -1/-1 counter on that creature",
			At:                 game.StepDraw,
			ControllerTurnOnly: true,
			Cards:              []uuid.UUID{target},
			Body:               giantOysterDrawStepCounter,
			Params:             game.EffectParams{Object: creatureRef},
			Duration:           &pinned,
		})
	}
	// The leave-or-untap trigger is about the Oyster as it is now; one that
	// has left or come back as a new object could never fire it.
	if ctx.IsNewSourceObjectAsThis(ctx.Source()) {
		return nil
	}
	oyster, ok := effects.BattlefieldCardForEffect(g, ctx.Source())
	if !ok {
		return nil
	}
	indefinite := game.IndefiniteDuration()
	return effects.DelayedOnEvent{
		Label:      "Giant Oyster — remove all -1/-1 counters from the creature",
		On:         []game.EventKind{game.EventUntapCard, game.EventLTB},
		Condition:  giantOysterLeftOrUntapped,
		CondParams: game.EffectParams{Object: game.ObjectRef{ID: oyster.InstanceID, Epoch: oyster.ObjectEpoch}},
		Body:       giantOysterRemoveCounters,
		Params:     game.EffectParams{Object: creatureRef},
		Duration:   &indefinite,
	}.Apply(ctx)
}

// giantOysterLeftOrUntappedMatch matches the Oyster's own untap, or its
// leaving the battlefield, while it is the object the trigger was made
// about.
func giantOysterLeftOrUntappedMatch(ev game.Event, _ *game.DelayedTrigger, g *game.Game, p game.EffectParams) bool {
	if p.Object.ID == uuid.Nil || ev.CardID != p.Object.ID {
		return false
	}
	switch ev.Kind {
	case game.EventUntapCard:
		c, ok := effects.BattlefieldCardForEffect(g, ev.CardID)
		return ok && c.ObjectEpoch == p.Object.Epoch
	case game.EventLTB:
		ref, ok := g.PermanentRefForEffect(ev.CardID)
		return ok && ref.Epoch == p.Object.Epoch
	}
	return false
}

// giantOysterCreature is the creature the trigger was made about, if it is
// still that object on the battlefield (CR 400.7).
func giantOysterCreature(g *game.Game, item *game.StackItem) (uuid.UUID, bool) {
	ref := item.Params.Object
	c, ok := effects.BattlefieldCardForEffect(g, ref.ID)
	if !ok || c.ObjectEpoch != ref.Epoch {
		return uuid.Nil, false
	}
	return ref.ID, true
}

func giantOysterPutCounter(g *game.Game, item *game.StackItem) error {
	id, ok := giantOysterCreature(g, item)
	if !ok {
		return nil
	}
	return effects.AddCounter{Target: id, Kind: game.CounterMinusOne, N: 1}.Apply(effects.NewContext(g, item))
}

func giantOysterClear(g *game.Game, item *game.StackItem) error {
	id, ok := giantOysterCreature(g, item)
	if !ok {
		return nil
	}
	n := effects.CounterCountOn(g, id, game.CounterMinusOne)
	if n <= 0 {
		return nil
	}
	return effects.AddCounter{Target: id, Kind: game.CounterMinusOne, N: -n}.Apply(effects.NewContext(g, item))
}
