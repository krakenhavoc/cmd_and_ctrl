package game

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// step_boundary_test.go — #9356. A step that begins because the table
// passed performs its state-based actions before anyone receives priority
// in it (CR 117.5, 703.3, 704.3), as one that begins any other way does.

// emptyLibraryAtUpkeep parks the table in seat's upkeep with that seat's
// library empty.
func emptyLibraryAtUpkeep(t *testing.T, g *Game, seat int) *Player {
	t.Helper()
	advanceToStepOfSeat(t, g, seat, StepUpkeep)
	g.Seats[seat].Library.Cards = nil
	return g.Seats[seat]
}

// passToEndOfStep passes until the round of passes that ends the step.
func passToEndOfStep(t *testing.T, g *Game) {
	t.Helper()
	seq, step, ord := g.Turn.Seq, g.Turn.Step, g.Turn.StepOrdinal
	for range 2 * len(g.Seats) {
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority in %s: %v", step, err)
		}
		if g.State != StateActive || g.Turn.Seq != seq || g.Turn.Step != step || g.Turn.StepOrdinal != ord {
			return
		}
	}
	t.Fatalf("the table passed twice round and %s did not end", step)
}

func TestEmptyLibraryDrawLosesInTheDrawStepItself(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	decked := emptyLibraryAtUpkeep(t, g, 2)

	passToEndOfStep(t, g)

	if !decked.Eliminated || decked.LossCause != LossEmptyDraw {
		t.Fatalf("after the draw step's draw: eliminated=%v cause=%q at %s; want out with %q (CR 704.5b)",
			decked.Eliminated, decked.LossCause, g.Turn.Step, LossEmptyDraw)
	}
	// ADR 0059 Decision 6: the rest of a departed player's turn is
	// skipped, and the next player still in the game has priority.
	if g.State != StateActive || g.Turn.ActiveSeat != 3 || g.Turn.Step != StepUpkeep || g.Turn.PriorityHolder != 3 {
		t.Errorf("play goes on at seat %d %s, holder %d, state %s; want seat 3's upkeep",
			g.Turn.ActiveSeat, g.Turn.Step, g.Turn.PriorityHolder, g.State)
	}
	if n := countEvents(g, EventPlayerEliminated); n != 1 {
		t.Errorf("%d eliminations, want 1", n)
	}
}

func TestEmptyLibraryDrawTakesTheTeamOutInTheDrawStep(t *testing.T) {
	for _, who := range []string{"primary", "secondary"} {
		t.Run(who, func(t *testing.T) {
			g := newTwoHeadedGiantGame(t)
			first := g.Turn.ActiveSeat
			for g.Turn.ActiveSeat == first || g.Turn.Step != StepUpkeep {
				if _, err := g.AdvanceStep(); err != nil {
					t.Fatalf("AdvanceStep: %v", err)
				}
			}
			active := g.Seats[g.Turn.ActiveSeat]
			decked := active
			if who == "secondary" {
				for _, p := range g.Seats {
					if p.ID != active.ID && !g.IsOpponent(active.ID, p.ID) {
						decked = p
					}
				}
			}
			decked.Library.Cards = nil

			passToEndOfStep(t, g)

			// CR 810.8a: the team loses, and the other one is the last standing.
			if g.State != StateEnded || g.Turn.Step != StepDraw {
				t.Fatalf("state %s at %s; want the game over in the draw step", g.State, g.Turn.Step)
			}
			for _, p := range g.Seats {
				if out := !g.IsOpponent(active.ID, p.ID); p.Eliminated != out {
					t.Errorf("%s eliminated=%v, want %v", p.Name, p.Eliminated, out)
				}
			}
			if decked.LossCause != LossEmptyDraw {
				t.Errorf("cause %q, want %q", decked.LossCause, LossEmptyDraw)
			}
		})
	}
}

// AdvanceStep over a stack drives the same passes, and the active player's
// standing end-turn pass is the same pass too: it ends with the turn of the
// player who lost.
func TestEmptyLibraryDrawUnderAStandingEndTurn(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	decked := emptyLibraryAtUpkeep(t, g, 1)
	if err := g.EndTurnByPassing(); err != nil {
		t.Fatalf("EndTurnByPassing: %v", err)
	}
	for i := 0; i < 8 && !decked.Eliminated && g.Turn.Step == StepUpkeep; i++ {
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
		g.SettlePassTurn()
	}
	if !decked.Eliminated {
		t.Fatalf("still in at %s", g.Turn.Step)
	}
	if g.PassingTurn() || g.Turn.ActiveSeat != 2 || g.Turn.Step != StepUpkeep || g.Turn.PriorityHolder != 2 {
		t.Errorf("passing=%v at seat %d %s holder %d; want seat 2 holding priority in its upkeep",
			g.PassingTurn(), g.Turn.ActiveSeat, g.Turn.Step, g.Turn.PriorityHolder)
	}
}

// CR 104.4a: everyone left loses in one check, and the game is a draw.
func TestEverybodyLosingAsTheStepBeginsIsADraw(t *testing.T) {
	g := newActiveGame(t)
	emptyLibraryAtUpkeep(t, g, 1)
	g.WithWriteLock(func() { g.Seats[0].Life = 0 })
	passToEndOfStep(t, g)
	want := GameOutcome{Kind: OutcomeDraw, Cause: OutcomeCauseAllLost}
	if g.Outcome == nil || *g.Outcome != want {
		t.Fatalf("outcome %+v, want %+v", g.Outcome, want)
	}
}

// "You can't lose the game" stops the loss at the check, and the attempt
// was before that check: it is not held against the player later (CR 704.5b
// asks about a draw "since the last time state-based actions were checked").
func TestCantLosePlayerKeepsPlayingAfterAnEmptyDraw(t *testing.T) {
	withCatalogGameEndGates(t)
	g := newFourPlayerActiveGame(t)
	me := emptyLibraryAtUpkeep(t, g, 1)
	angel := seedGatePermanent(g, me, testAngelOracle, "Test Platinum Angel")
	passToEndOfStep(t, g)
	if me.Eliminated || g.Turn.ActiveSeat != 1 || g.Turn.Step != StepDraw || g.Turn.PriorityHolder != 1 {
		t.Fatalf("eliminated=%v at seat %d %s; want seat 1 with priority in its draw step",
			me.Eliminated, g.Turn.ActiveSeat, g.Turn.Step)
	}
	destroyGate(t, g, angel)
	runChecks(g)
	if me.Eliminated {
		t.Error("lost for a draw attempted before the last check")
	}
}

// The state-based actions come before the step's own triggers go on the
// stack (CR 704.3), so a player who has lost puts nothing there.
func TestStateBasedActionsComeBeforeTheStepsTriggers(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	advanceToStepOfSeat(t, g, 3, StepEnd)
	rec := seedUpkeepWatcher(t, g, g.Seats[2])
	g.WithWriteLock(func() {
		// No hand-size discard to stop at on the way to the upkeep.
		g.Seats[3].Hand.Cards = nil
		g.Seats[2].Life = 0
	})

	passToEndOfStep(t, g)

	if !g.Seats[2].Eliminated {
		t.Fatalf("a player at 0 life is still in at %s", g.Turn.Step)
	}
	if n := len(g.StackMeta); n != 0 {
		t.Errorf("%d stack items controlled by a player who has left", n)
	}
	if rec.resolutions != 0 {
		t.Errorf("the departed player's trigger resolved")
	}
}

// Undo lands before the pass, and the same pass loses the game again. So
// does the pass of a game restored from a snapshot.
func TestEmptyLibraryDrawAcrossUndoAndRestore(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	emptyLibraryAtUpkeep(t, g, 2)
	before := g.Clone()
	snap := g.CaptureSnapshot()
	passToEndOfStep(t, g)
	if !g.Seats[2].Eliminated {
		t.Fatal("setup: not eliminated")
	}

	g.WithWriteLock(func() { g.RestoreFrom(before) })
	if g.Seats[2].Eliminated || g.Turn.Step != StepUpkeep || g.Turn.ActiveSeat != 2 {
		t.Fatalf("undo: eliminated=%v at seat %d %s", g.Seats[2].Eliminated, g.Turn.ActiveSeat, g.Turn.Step)
	}
	passToEndOfStep(t, g)
	if !g.Seats[2].Eliminated {
		t.Error("the pass after the undo did not lose the game")
	}

	r, err := snap.RestoreStrict()
	if err != nil {
		t.Fatalf("restore: %v", err)
	}
	passToEndOfStep(t, r)
	if !r.Seats[2].Eliminated || r.Turn.ActiveSeat != 3 {
		t.Errorf("restored game: eliminated=%v, seat %d's turn", r.Seats[2].Eliminated, r.Turn.ActiveSeat)
	}
}

// A game saved by an older server in the middle of such a draw step still
// has the attempt on the player, and loses them as the step ends.
func TestAttemptSavedBeforeTheCheckLosesAtTheNextStep(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	advanceToStepOfSeat(t, g, 1, StepDraw)
	g.WithWriteLock(func() { g.Seats[1].AttemptedEmptyDraw = true })
	r, err := g.CaptureSnapshot().RestoreStrict()
	if err != nil {
		t.Fatalf("restore: %v", err)
	}
	passToEndOfStep(t, r)
	if !r.Seats[1].Eliminated {
		t.Errorf("still in at %s", r.Turn.Step)
	}
}

// A CR 514.3a window's closing pass begins another cleanup step, and when
// that one ends the turn, the next upkeep has the same boundary: its
// triggers used to wait for the draw step.
func TestUpkeepAfterASecondCleanupStepHasItsBoundary(t *testing.T) {
	g := newActiveGame(t)
	advanceToStepOfSeat(t, g, 0, StepEnd)
	bear := pushScopedTestCreature(g, g.Seats[0].ID, 1, 1)
	g.WithWriteLock(func() {
		g.RegisterScopedEffectForEffect(uuid.New(), g.PinnedObjectsLocked(bear),
			[]Mod{ModifyPTMod(3, 3)}, g.UntilEndOfTurnDuration(), "test — +3/+3 until end of turn")
	})
	if err := g.AddCounter(bear, "-1/-1", 2); err != nil {
		t.Fatalf("AddCounter: %v", err)
	}
	seedUpkeepWatcher(t, g, g.Seats[1])
	passToEndOfStep(t, g)
	if g.Turn.Step != StepCleanup || g.Turn.PriorityHolder != 0 {
		t.Fatalf("setup: at %s holder %d, want a CR 514.3a window", g.Turn.Step, g.Turn.PriorityHolder)
	}

	passToEndOfStep(t, g)

	if g.Turn.ActiveSeat != 1 || g.Turn.Step != StepUpkeep {
		t.Fatalf("at seat %d %s, want seat 1's upkeep", g.Turn.ActiveSeat, g.Turn.Step)
	}
	if len(g.PendingTriggers) != 0 || len(g.StackMeta) != 1 {
		t.Errorf("%d triggers waiting, %d on the stack; want the upkeep trigger on the stack",
			len(g.PendingTriggers), len(g.StackMeta))
	}
}

// CR 514.1, 514.3a: the check comes after the discard. A check made while
// the discard is owed would perform the state-based action early, find
// nothing at the real one and end the turn without the window.
func TestCleanupCheckWaitsForTheDiscard(t *testing.T) {
	for name, enter := range map[string]func(*testing.T, *Game){
		"pass": passToEndOfStep,
		"advance_step": func(t *testing.T, g *Game) {
			t.Helper()
			if _, err := g.AdvanceStep(); err != nil {
				t.Fatalf("AdvanceStep: %v", err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			g := newActiveGame(t)
			p := g.Seats[0]
			bear := pushScopedTestCreature(g, p.ID, 1, 1)
			fillHandTo(t, g, p, 8)
			advanceTo(t, g, StepEnd)
			for p.Hand.Size() > 8 {
				p.Hand.Cards = p.Hand.Cards[:8]
			}
			g.WithWriteLock(func() {
				g.RegisterScopedEffectForEffect(uuid.New(), g.PinnedObjectsLocked(bear),
					[]Mod{ModifyPTMod(3, 3)}, g.UntilEndOfTurnDuration(), "test — +3/+3 until end of turn")
			})
			if err := g.AddCounter(bear, "-1/-1", 2); err != nil {
				t.Fatalf("AddCounter: %v", err)
			}

			enter(t, g)

			if g.Turn.Step != StepCleanup || g.DiscardPending[p.ID] != 1 {
				t.Fatalf("setup: at %s owing %v, want a cleanup discard", g.Turn.Step, g.DiscardPending)
			}
			if !g.Battlefield.Contains(bear) {
				t.Error("the state-based action was performed before the discard")
			}
			if err := g.DiscardSelection(p.ID, []uuid.UUID{p.Hand.Cards[0].InstanceID}); err != nil {
				t.Fatalf("DiscardSelection: %v", err)
			}
			if g.Battlefield.Contains(bear) {
				t.Error("the 0-toughness creature is still on the battlefield")
			}
			if g.Turn.Step != StepCleanup || g.Turn.PriorityHolder != 0 {
				t.Errorf("at seat %d %s holder %d; want the CR 514.3a window",
					g.Turn.ActiveSeat, g.Turn.Step, g.Turn.PriorityHolder)
			}
		})
	}
}

// CR 509.1, 509.2: blockers are declared before anyone receives priority,
// so before state-based actions are checked. The declaration's end runs
// the check.
func TestBlockDeclarationComesBeforeTheCheck(t *testing.T) {
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	attacker := pushScopedTestCreature(g, g.Seats[0].ID, 2, 2)
	pushScopedTestCreature(g, g.Seats[1].ID, 2, 2)
	cardByIDForUntapTest(g, attacker).SummonedThisTurn = false
	advanceTo(t, g, StepDeclareAttackers)
	if err := g.DeclareAttacker(attacker, g.Seats[1].ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	runChecks(g)
	doomed := pushScopedTestCreature(g, g.Seats[0].ID, 1, 1)
	g.WithWriteLock(func() { cardByIDForUntapTest(g, doomed).Counters = map[string]int{"-1/-1": 1} })

	passToEndOfStep(t, g)

	if g.Turn.Step != StepDeclareBlockers || g.Turn.PriorityHolder != NoPriority {
		t.Fatalf("setup: at %s holder %d, want a parked declaration", g.Turn.Step, g.Turn.PriorityHolder)
	}
	if !g.Battlefield.Contains(doomed) {
		t.Error("state-based actions were checked before blockers were declared")
	}
	if err := g.FinishBlocks(g.Seats[1].ID); err != nil {
		t.Fatalf("FinishBlocks: %v", err)
	}
	if g.Battlefield.Contains(doomed) {
		t.Error("the check did not run as the active player received priority")
	}
}

// CR 502.4: a trigger from the untap step, or from the cleanup before it,
// waits for the upkeep. It does not go on the stack while the active
// player is still choosing what untaps.
func TestUntapQuestionHoldsTheBoundary(t *testing.T) {
	g := newActiveGame(t)
	const orb = "winter-orb"
	seat1 := g.Seats[1]
	advanceToStepOfSeat(t, g, 0, StepEnd)
	land := pushTappedPermanent(g, seat1.ID, "Forest", "", "Land", true)
	pushTappedPermanent(g, seat1.ID, "Island", "", "Land", true)
	pushTappedPermanent(g, seat1.ID, "Orb", orb, "Artifact", false)
	withCatalogUntapCaps(t, capOverLands(orb, 1))
	fired := 0
	g.WithWriteLock(func() {
		g.ScheduleDelayedTriggerForEffect(DelayedTrigger{
			Controller: seat1.ID, Label: "probe", At: StepUntap,
			Body: testBody(func(*Game, *StackItem) error { fired++; return nil }),
		})
	})

	passToEndOfStep(t, g)

	prompt := openUntapChoice(t, g)
	if len(g.StackMeta) != 0 {
		t.Errorf("%d items on the stack during the untap step", len(g.StackMeta))
	}
	if err := g.ResolveUntapChoice(prompt.ID, seat1.ID, []uuid.UUID{land}); err != nil {
		t.Fatalf("ResolveUntapChoice: %v", err)
	}
	if g.Turn.Step != StepUpkeep || len(g.StackMeta) != 1 || len(g.PendingTriggers) != 0 {
		t.Errorf("at %s with %d on the stack and %d waiting; want the trigger on the stack in the upkeep",
			g.Turn.Step, len(g.StackMeta), len(g.PendingTriggers))
	}
	settleStack(t, g)
	if fired != 1 {
		t.Errorf("resolved %d times, want 1", fired)
	}
}

// CR 703.3: a draw waiting on a replacement question is a turn-based
// action still under way, so nothing is checked until it is answered. The
// answer runs the check.
func TestDrawStepQuestionHoldsTheCheck(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	decked := emptyLibraryAtUpkeep(t, g, 1)
	milled := 0
	may := dredgeStyleReplacement(decked.ID, &milled, "may skip")
	may.Optional = true
	g.WithWriteLock(func() {
		g.RegisterReplacementForTest(may)
		g.Seats[3].Life = 0
	})

	passToEndOfStep(t, g)

	if len(g.PendingChoices) != 1 {
		t.Fatalf("setup: %d prompts, want the draw's question", len(g.PendingChoices))
	}
	if g.Seats[3].Eliminated {
		t.Error("state-based actions were checked in the middle of the draw")
	}
	if err := g.ResolveOptionalReplacement(g.PendingChoices[0].ID, decked.ID, false); err != nil {
		t.Fatalf("ResolveOptionalReplacement: %v", err)
	}
	if !decked.Eliminated || !g.Seats[3].Eliminated || g.Turn.ActiveSeat != 2 {
		t.Errorf("eliminated: seat 1 %v, seat 3 %v; seat %d's turn", decked.Eliminated, g.Seats[3].Eliminated, g.Turn.ActiveSeat)
	}
}

// stepEntryWithoutBoundary is every function that runs the step entry
// hooks without going through beginStepLocked, and who runs the CR 117.5
// boundary instead.
var stepEntryWithoutBoundary = map[string]string{
	"beginStepLocked":             "is the boundary",
	"runStepEntryHooksLocked":     "the walk past a step that does not begin; its caller's boundary",
	"finishStepEntryLocked":       "the walk past a skipped step; its caller's boundary, or finishReplacementResumeLocked after a CR 616 answer",
	"exitUntapStepLocked":         "the walk out of untap; its caller's boundary, or the untap answer's",
	"exitCleanupStepLocked":       "the walk out of cleanup; its caller's boundary, or exitCleanupStepOnAnswerLocked",
	"resumeTurnChangeLocked":      "its caller's: answerTurnSkipOrderLocked's, or the departure that called advancePastEliminatedLocked",
	"advancePastEliminatedLocked": "the state-check loop it is called from goes round again; concedeLocked ends in the checks",
	"finishEndingTheTurnLocked":   "runs stateChecksLocked itself, inside runStateChecksLocked",
	"EndCombatPhaseForEffect":     "inside a resolution, whose own boundary follows it",
	// Not run: the first upkeep of the game is entered as it always was, and
	// its first check is the next action's. CR 117.5 puts it here too;
	// TestRestartWithAShortDeckLosesAtTheFirstCheck asserts otherwise.
	"EndStepWithoutChecksForTest": "none: a corpus board from before #9356",
	"settleMulliganLocked":        "the first action's",
	"restartTailEntered":          "the entry answer's, or the first action's",
	"releaseHeldFirstStepLocked":  "the starting-player answer's checks, or the departure's",
}

// TestEveryStepEntryHasItsBoundary fails when a new path begins a step
// without beginStepLocked, or a listed one stops needing its reason.
func TestEveryStepEntryHasItsBoundary(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]bool{}
	fset := token.NewFileSet()
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, e.Name(), nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range f.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok {
				continue
			}
			ast.Inspect(fn, func(n ast.Node) bool {
				if sel, ok := n.(*ast.SelectorExpr); ok && sel.Sel.Name == "runStepEntryHooksLocked" {
					found[fn.Name.Name] = true
				}
				return true
			})
		}
	}
	for name := range found {
		if stepEntryWithoutBoundary[name] == "" {
			t.Errorf("%s runs runStepEntryHooksLocked: use beginStepLocked, or say here who runs the CR 117.5 boundary", name)
		}
	}
	for name := range stepEntryWithoutBoundary {
		if !found[name] {
			t.Errorf("%s is listed but no longer runs runStepEntryHooksLocked", name)
		}
	}
}
