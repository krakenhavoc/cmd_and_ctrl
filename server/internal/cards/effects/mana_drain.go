package effects

import (
	"strconv"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mana Drain — Instant {U}{U} (EDHREC rank 117):
//
//	"Counter target spell. At the beginning of your next main phase,
//	 add an amount of {C} equal to that spell's mana value."
//
// Counterspell with a refund. The mana value is read off the
// countered spell WHILE IT IS STILL ON THE STACK — CR 202.3e, so an
// X spell counts its chosen X — and BEFORE CounterTarget runs, which
// is the last moment the card is findable there. The refund is a
// CR 603.7 delayed trigger that resolves through the new AddMana
// primitive; nothing is added for a mana value of 0 (a countered
// ability, a land-like spell) or for a countered ability item, which
// has no card to read.
//
// "Your next main phase" is whichever main phase begins next on a turn of
// the caster's: this turn's second, one an effect added to this turn
// (Aggravated Assault), or the first of their next turn when this turn
// ends without another. See AtYourNextMainPhase.
func init() {
	Register(Spec{
		OracleID:     "74d3277a-38e5-4732-afed-084a56148f20",
		Name:         "Mana Drain",
		Completeness: CompletenessFull,
		// #4734: a counterspell (the enumerator reads the counter itself;
		// remove, as sweep ruling 8's stack removal). #6657: and the
		// refund, the countered spell's mana value.
		Purpose: game.Purpose{Answers: game.AnswerRemove, CounterRefundsMana: true, Targets: game.ForTargets(CountersTarget(0))},
		Targets: TargetSpell("target spell"),
		OnResolve: func(item *game.StackItem, ctx *Context) error {
			if len(item.Targets) == 0 {
				return nil
			}
			stackID := item.Targets[0].ID
			mv := 0
			if ctx.Game.StackItemForEffect(stackID) != nil {
				if card, ok := ctx.Game.LookupCardForEffect(stackID); ok {
					mv, _ = ctx.Game.ManaValueForEffect(card)
				}
			}
			if err := (CounterTarget{StackID: stackID}).Apply(ctx); err != nil {
				return err
			}
			if mv <= 0 {
				return nil
			}
			return AtYourNextMainPhase("Mana Drain — add {C} × "+strconv.Itoa(mv), ManaDrainRefundBody, game.EffectParams{Amount: mv}).Apply(ctx)
		},
	})
}

// The refund itself is manaDrainRefundBody (delayed_bodies.go): the
// mana value it adds rides as the trigger's params (ADR 0041 phase 3,
// #1497), not as a captured int.

// yourNextMainPhaseBegan is "at the beginning of your next main phase": a
// main phase, first or not (CR 505.1a), begins on the turn of the delayed
// trigger's controller. An on-disk key.
var yourNextMainPhaseBegan = game.DelayedCondition("main-phase/your-next-main-phase-began",
	func(ev game.Event, dt *game.DelayedTrigger, g *game.Game, _ game.EffectParams) bool {
		return ev.Kind == game.EventStepBegan &&
			(ev.Step == game.StepPrecombatMain || ev.Step == game.StepPostcombatMain) &&
			g.IsActiveTeamPlayerLocked(dt.Controller)
	})

// AtYourNextMainPhase is "at the beginning of your next main phase, <body>"
// (Mana Drain, Mana Sculpt, Scattering Stroke): a CR 603.7 delayed trigger
// with no stated duration, so it waits, however many turns, for the next
// main phase of either kind that really begins on its controller's turn, and
// fires once (CR 603.7b). It watches the phase begin rather than naming a
// step, because which kind comes next is not known as it is scheduled:
// phases may still be added to this turn, or the turn may end early. The
// phase in progress has already begun, so it never counts.
//
// "Your next FIRST main phase" (Plasm Capture) is
// ScheduleDelayedTrigger{At: game.StepPrecombatMain, ControllerTurnOnly: true}.
func AtYourNextMainPhase(label string, body game.BodyRef, params game.EffectParams) DelayedOnEvent {
	d := game.IndefiniteDuration()
	return DelayedOnEvent{
		Label:     label,
		On:        []game.EventKind{game.EventStepBegan},
		Condition: yourNextMainPhaseBegan,
		Body:      body,
		Params:    params,
		Duration:  &d,
	}
}
