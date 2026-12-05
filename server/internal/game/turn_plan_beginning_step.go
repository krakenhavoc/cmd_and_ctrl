package game

import "github.com/google/uuid"

// turn_plan_beginning_step.go — "after this phase, there is an additional untap /
// upkeep / draw step" (Untap, Upkeep, Draw; Unknown Event, gap7 f181, #6479).
//
// CR 500.10: "Some effects add a step after a particular phase. In that case,
// that effect first creates the phase which normally contains that step directly
// after the specified phase. Any other steps that phase would normally have are
// skipped." The three steps of the beginning phase are each such a step: the new
// phase holds that step and nothing else, directly after the phase in progress,
// spliced where AddUpkeepStepsAfterThisPhaseForEffect splices (CR 500.8: the most
// recently created phase happens first). Nothing says "you get", so CR 500.10a's
// restriction does not apply and it is the active player's step whoever's it is.
//
// An added untap step untaps the active player's permanents (CR 502.3), an added
// upkeep gives priority and fires "at the beginning of your upkeep", an added draw
// step draws a card for the active player (CR 504.1): the step's own action runs
// as the cursor lands there, as any step's does.

// AddBeginningStepAfterThisPhaseForEffect adds one phase holding `step` (StepUntap,
// StepUpkeep or StepDraw) directly after the phase in progress and returns its phase
// id, or 0 and nothing added for any other step. Emits EventPhasesAdded with Step.
//
// Caller must hold g.mu.
func (g *Game) AddBeginningStepAfterThisPhaseForEffect(source uuid.UUID, step Step) int {
	if step != StepUntap && step != StepUpkeep && step != StepDraw {
		return 0
	}
	g.ensureTurnPlanLocked()
	at := 0
	for at < len(g.TurnPlan) && g.TurnPlan[at].PhaseID == g.Turn.PhaseID {
		at++
	}
	g.NextPhaseID++
	id := g.NextPhaseID
	g.TurnPlan = splicePlan(g.TurnPlan, at, []PlannedStep{{Step: step, PhaseID: id}})
	g.EmitEvent(Event{
		Kind:   EventPhasesAdded,
		Actor:  g.activePlayerIDLocked(),
		Source: source,
		Amount: 1,
		Step:   step,
		Label:  string(step),
	})
	return id
}
