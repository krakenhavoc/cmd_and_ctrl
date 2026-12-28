package game

// step_boundary.go — a step begins, and then somebody receives priority
// (CR 117.3a, 117.5, 703.3, 704.3; #9356).
//
// The two halves are separate functions because a step's entry can walk
// the cursor on through steps that grant nobody priority (untap, a
// cleanup step with nothing in it, a skipped step), so the entry hooks
// recurse. The boundary belongs once, at the end of the walk, in the step
// whose priority is about to be granted. beginStepLocked is both halves,
// and it is what a caller that moves the cursor uses. The pass that ended
// a step used to run the entry hooks and then only put the waiting
// triggers on the stack, so a player who drew from an empty library in
// their draw step played on until somebody's next action ran the checks.
//
// The callers of runStepEntryHooksLocked itself are the ones inside that
// walk, and the ones whose own caller owes the boundary.
// TestEveryStepEntryHasItsBoundary holds the list, with each reason.

// beginStepLocked begins the step the cursor is on: its entry hooks, then
// the boundary at which a player would receive priority in the step the
// hooks left the cursor on.
//
// Caller must hold g.mu in write mode.
func (g *Game) beginStepLocked() {
	g.runStepEntryHooksLocked()
	g.stepEntryBoundaryLocked()
}

// stepEntryBoundaryLocked performs state-based actions and puts waiting
// triggers on the stack (CR 117.5) once a step's turn-based actions are
// dealt with. Nothing is checked when the game is over, or while the step
// still has a turn-based action to finish (stepEntryUnfinishedLocked). The
// layers are recomputed either way: the entry's own sweeps have run, and
// the board that players look at while they answer has to show it.
//
// Caller must hold g.mu in write mode.
func (g *Game) stepEntryBoundaryLocked() {
	if g.State != StateActive {
		return
	}
	if g.stepEntryUnfinishedLocked() {
		g.RecomputeLayersIfStaleLocked()
		return
	}
	g.runStateChecksLocked()
}

// stepEntryUnfinishedLocked reports whether the step the cursor is on is
// still waiting for a player to finish one of its turn-based actions.
// Those come before state-based actions are checked and before triggers go
// on the stack (CR 703.3), and nobody is about to receive priority. The
// answer runs the boundary itself.
//
//   - Priority is parked (NoPriority): an untap step on its CR 502.3
//     question, the block declaration (CR 509.1), a cleanup step on the
//     hand-size discard (CR 514.1), or a turn change on its own question.
//     The cleanup step is the one where checking early would lose
//     something: its CR 514.3a window depends on whether the check after
//     the discard performs anything.
//   - A CR 616 question about the action itself is open: a draw that
//     waits for its replacements has not happened yet.
//
// A player who has left the active seat waits for nothing.
//
// Caller must hold g.mu.
func (g *Game) stepEntryUnfinishedLocked() bool {
	if g.ActiveSeatLeftPending {
		return false
	}
	if g.Turn.PriorityHolder == NoPriority {
		return true
	}
	for _, c := range g.PendingChoices {
		if c != nil && c.replacementResume != nil && g.ChoicePromptBlocksTable(c) {
			return true
		}
	}
	return false
}

// EndStepWithoutChecksForTest moves to the next step and places waiting
// triggers with no state-based action check, as a pass did before #9356.
func (g *Game) EndStepWithoutChecksForTest() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.advanceCursorLocked()
	g.runStepEntryHooksLocked()
	g.drainPendingTriggersAPNAPLocked()
}
