package game

import "github.com/google/uuid"

// last_strike.go — S8-17 (#6479): a third combat damage step, for the
// Un keywords last strike and triple strike.
//
// Neither keyword is in the Comprehensive Rules; both are defined by
// their reminder text (Unstable, Unfinity):
//
//   - Last strike: "This creature deals combat damage after creatures
//     without last strike."
//   - Triple strike: "This creature deals first-strike, regular, and
//     last-strike combat damage."
//
// They are built the way CR 510.4 and 702.7b build first and double
// strike. As the FIRST combat damage step begins (the first-strike step
// when it exists, else the regular one), the combatants with last strike
// or triple strike are recorded (lastStrikeStepParticipants). A non-empty
// record gives the combat a last-strike step after the regular one
// (StepLastStrikeDamage), spliced into the turn plan then: the step is
// not part of the template, so a turn without it, and every restore
// point written before it, has the plan it always had. Its participants are the record plus any
// combatant that has triple strike now, as the regular step's are "the
// rest plus any that has double strike now". A creature in the record
// deals no regular damage unless it has triple strike. Triple strike also
// puts its creature in the first-strike step and the regular step, as
// double strike does. The step grants priority like every combat damage
// step, so its damage's triggers resolve before end of combat.
//
// It is plain data on Game: one more participation record, cleared,
// cloned and snapshotted with firstStrikeStepParticipants. No route from
// Game to a func.

const (
	// KeywordLastStrike is last strike's canonical token.
	KeywordLastStrike = "last strike"
	// KeywordTripleStrike is triple strike's canonical token.
	KeywordTripleStrike = "triple strike"
)

// lastStrikeStepParticipantSetLocked is the attacking and blocking
// creatures that have last strike or triple strike right now. Read once,
// as the first combat damage step begins.
//
// Caller must hold g.mu, with layers recomputed.
func (g *Game) lastStrikeStepParticipantSetLocked() map[uuid.UUID]bool {
	var out map[uuid.UUID]bool
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.AttackingTarget == uuid.Nil && c.BlockingTarget == uuid.Nil {
			continue
		}
		if !HasKeyword(c, KeywordLastStrike) && !HasKeyword(c, KeywordTripleStrike) {
			continue
		}
		if out == nil {
			out = map[uuid.UUID]bool{}
		}
		out[c.InstanceID] = true
	}
	return out
}

// recordLastStrikeStepLocked takes the last-strike record as the first
// combat damage step begins and, when it is not empty, splices the
// last-strike step into the turn plan directly after this combat's
// regular combat damage step.
//
// Caller must hold g.mu (write), with layers recomputed.
func (g *Game) recordLastStrikeStepLocked() {
	g.lastStrikeStepParticipants = g.lastStrikeStepParticipantSetLocked()
	if len(g.lastStrikeStepParticipants) == 0 {
		return
	}
	// Only from the cursor's own combat damage steps: a caller that
	// deals combat damage past the cursor has no combat in the plan.
	if g.Turn.Step != StepCombatDamage && g.Turn.Step != StepFirstStrikeDamage {
		return
	}
	g.ensureTurnPlanLocked()
	at := 0
	if g.Turn.Step != StepCombatDamage {
		for i, p := range g.TurnPlan {
			if p.PhaseID == g.Turn.PhaseID && p.Step == StepCombatDamage {
				at = i + 1
				break
			}
		}
	}
	for _, p := range g.TurnPlan {
		if p.PhaseID == g.Turn.PhaseID && p.Step == StepLastStrikeDamage {
			return
		}
	}
	g.TurnPlan = splicePlan(g.TurnPlan, at, []PlannedStep{{Step: StepLastStrikeDamage, PhaseID: g.Turn.PhaseID}})
}

// resolveLastStrikeCombatDamageLocked is the last-strike step's
// turn-based action: its participants deal their combat damage, then
// the state checks and trigger drain run before the active player
// receives priority, as in the other two steps.
//
// Caller must hold g.mu (write).
func (g *Game) resolveLastStrikeCombatDamageLocked() {
	if g.State != StateActive {
		return
	}
	g.RecomputeLayersIfStaleLocked()
	g.assignAndDealCombatDamageLocked(CombatStepLastStrike)
	g.runStateChecksLocked()
}
