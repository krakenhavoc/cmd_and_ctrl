package game

import "testing"

// loop_stop_hand_pass_test.go is #6761 at a table of people: after a
// loop notice's "stop here" the table goes on.
//
// Precon seed 32022 stalled in a declare-attackers step: an activated
// ability had resolved 25 times with two triggers still under it, its
// controller answered the CR 732 shortcut with "stop here", and the
// next seat's pass was never applied. That pass was a bot runner's
// hold (internal/aiseat), not the engine's. This pins the engine half
// for human seats, whose autopass the notice pauses but whose pass by
// hand it must never refuse: every pass after the stop is accepted,
// the item left under the loop resolves, and the step ends.
func TestPassesByHandGoOnAfterAnActivationLoopsStopHere(t *testing.T) {
	const threshold = 3
	g := newActiveGame(t)
	g.LoopThreshold = threshold
	advanceTo(t, g, StepPrecombatMain)
	src := pushFreeActivationSource(g, g.Seats[0])

	// Something under the loop, as Omo's attack trigger was: the
	// second ability, activated and left on the stack.
	if err := g.ActivateCatalogAbility(g.Seats[0].ID, src, 1, ActivateAbilityParams{}); err != nil {
		t.Fatalf("ActivateCatalogAbility(1): %v", err)
	}
	for i := 0; i < threshold; i++ {
		activateFree(t, g, src, 0)
	}
	if g.LoopNotice == nil {
		t.Fatalf("no loop notice after %d free activations", threshold)
	}
	if n := len(g.StackMeta); n != 1 {
		t.Fatalf("stack holds %d items at the notice, want the one left under the loop", n)
	}

	answerLoopShortcut(t, g, 0)
	if g.LoopNotice == nil {
		t.Fatal("stop here took the notice down; it should leave the table where the breaker put it")
	}
	if g.blockingChoiceLocked() != nil {
		t.Fatalf("a %s choice still blocks the table after stop here", g.blockingChoiceLocked().Kind)
	}

	// Each seat passes by hand. Every pass is applied: priority moves
	// on, and the last one resolves the item under the loop.
	step, turn := g.Turn.Step, g.Turn.Seq
	for i := 0; i < len(g.Seats); i++ {
		holder := g.Turn.PriorityHolder
		if err := g.PassPriority(); err != nil {
			t.Fatalf("pass %d after stop here: %v", i+1, err)
		}
		if i < len(g.Seats)-1 && g.Turn.PriorityHolder == holder {
			t.Fatalf("pass %d after stop here was not applied: seat %d still holds priority", i+1, holder)
		}
	}
	if n := len(g.StackMeta); n != 0 {
		t.Fatalf("stack holds %d items after a full round of passes, want it resolved", n)
	}

	// An empty stack and another round: the step ends.
	passAroundOnce(t, g)
	if g.Turn.Step == step && g.Turn.Seq == turn {
		t.Errorf("still in %s after passing round an empty stack: the table stalled after stop here", step)
	}
}
