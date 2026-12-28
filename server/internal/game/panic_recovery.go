package game

// panic_recovery.go is the engine's half of ADR 0244 (#7507): putting a
// game back after a mutation that panicked half way through.

import "github.com/google/uuid"

// RestoreAfterPanic is RestoreFrom for a mutation that did not return.
//
// An undo starts from a game at rest, so RestoreFrom leaves alone the
// fields that are always at their zero value between mutations: the
// nesting counters, the re-entrancy guards and the scratch state one
// locked call sets for itself. Most are put back by a defer, which runs
// during a panic too, but not all, and a counter left at one would make
// the engine quietly skip work for the rest of the game. Here each is
// put back to rest.
//
// The table settings go back too. An undo keeps the live ones on
// purpose (ADR 0075 §2.3), but a settings change that panicked was
// never made.
//
// TestRestoreAfterPanicAccountsForEveryField fails on a Game field that
// neither function handles and nobody has explained.
//
// Caller MUST hold g.mu (write).
func (g *Game) RestoreAfterPanic(src *Game) {
	g.Settings = src.Settings

	g.harvestDepth = 0
	g.teamStepEcho = nil
	g.leavingTogether = nil
	g.arriving = nil
	g.mixedEntry = uuid.Nil
	g.loopReplaying = false
	g.simultaneousExit = nil
	g.payingAttackCost = false
	g.phasingOut = nil
	g.stateTriggerHold = 0
	g.stateTriggerChecking = false
	g.lifelinkHold = 0
	g.lifelinkOwed = nil
	g.landingEntryCounters = uuid.Nil
	g.counterPlacerScope = nil
	g.entryView = nil
	g.resolutionDepth = 0
	g.carriedCause = nil
	g.putByEntering = 0
	g.stepSites = stepSites{}
	g.promptKeys = promptKeyState{}
	g.scopedEffectMemo = scopedEffectAdapterMemo{}
	g.layerPassing = false
	// No trial can be running: trials hold the read lock.
	g.trialLogLent.Store(false)

	g.RestoreFrom(src)
}
