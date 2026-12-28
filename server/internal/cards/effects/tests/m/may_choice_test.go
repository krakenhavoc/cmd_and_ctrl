package testsm

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// testMayYes / testMayNo / testMayOrder are what the keyed probe answer
// (testMayProbe) records (#4253 retired the OnYes / OnNo closures): how
// many times each branch ran, and the order things happened in.
var (
	testMayYes, testMayNo int
	testMayOrder          []string
	testMayProbe          = effects.MayYesNo("test/4253-may-choice-probe",
		func(*effects.Context, game.ConfirmAnswer) error {
			testMayYes++
			testMayOrder = append(testMayOrder, "yes")
			return nil
		},
		func(*effects.Context, game.ConfirmAnswer) error {
			testMayNo++
			testMayOrder = append(testMayOrder, "no")
			return nil
		})
)

// resetMayProbe zeroes testMayProbe's record.
func resetMayProbe() { testMayYes, testMayNo, testMayOrder = 0, 0, nil }

// TestMayChoiceRunsExactlyOneBranchInOrder is the primitive's core
// contract: the yes branch runs on yes, the no branch on no, each
// exactly once, and neither runs before the answer arrives.
func TestMayChoiceRunsExactlyOneBranchInOrder(t *testing.T) {
	for _, tc := range []struct {
		name            string
		answer          bool
		wantYes, wantNo int
	}{
		{"yes", true, 1, 0},
		{"no", false, 0, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			resetMayProbe()
			g.WithWriteLock(func() {
				ctx := effects.NewContext(g, &game.StackItem{Controller: me.ID})
				testMayOrder = append(testMayOrder, "before")
				if err := (effects.MayChoice{
					Question: "test — do the thing?",
					Then:     testMayProbe,
				}).Apply(ctx); err != nil {
					t.Fatalf("Apply: %v", err)
				}
			})
			if testMayYes != 0 || testMayNo != 0 {
				t.Fatal("no branch runs until the prompt is answered")
			}
			if len(g.PendingChoices) != 1 || g.PendingChoices[0].Chooser != me.ID {
				t.Fatalf("the prompt is addressed to the controller: %+v", g.PendingChoices)
			}
			effectstest.AnswerMayChoice(t, g, me.ID, tc.answer)
			if testMayYes != tc.wantYes || testMayNo != tc.wantNo {
				t.Errorf("yes ran %d (want %d), no ran %d (want %d)", testMayYes, tc.wantYes, testMayNo, tc.wantNo)
			}
			if order := testMayOrder; len(order) != 2 || order[0] != "before" {
				t.Errorf("the branch runs after the rest of the effect, not before it: %v", order)
			}
			if len(g.PendingChoices) != 0 {
				t.Errorf("the prompt is dequeued before its branch runs: %+v", g.PendingChoices)
			}
		})
	}
}

// TestMayChoiceCanBeAddressedToAnotherSeat is the half #568 builds on:
// Player names any seat, and only that seat may answer.
func TestMayChoiceCanBeAddressedToAnotherSeat(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	resetMayProbe()
	g.WithWriteLock(func() {
		ctx := effects.NewContext(g, &game.StackItem{Controller: me.ID})
		if err := (effects.MayChoice{
			Player:   opp.ID,
			Question: "test — will you?",
			Then:     testMayProbe,
		}).Apply(ctx); err != nil {
			t.Fatalf("Apply: %v", err)
		}
	})
	c := effectstest.LatestConfirmFor(g, opp.ID)
	if c == nil {
		t.Fatalf("the prompt is addressed to the opponent: %+v", g.PendingChoices)
	}
	if err := g.ResolveConfirm(c.ID, me.ID, true); err == nil {
		t.Error("only the chooser may answer")
	}
	if testMayYes != 0 || testMayNo != 0 {
		t.Fatal("a refused answer runs no branch")
	}
	effectstest.AnswerMayChoice(t, g, opp.ID, true)
	if testMayYes != 1 {
		t.Error("the opponent's yes runs the branch")
	}
}

// TestMayChoiceBlocksTheTableUntilAnswered — the prompt is gated like
// every other resolution-time decision (#791): the cursor does not
// walk past a question whose answer is the rest of the card.
func TestMayChoiceBlocksTheTableUntilAnswered(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	g.WithWriteLock(func() {
		ctx := effects.NewContext(g, &game.StackItem{Controller: me.ID})
		if err := (effects.MayChoice{Question: "test — do the thing?", Then: testMayProbe}).Apply(ctx); err != nil {
			t.Fatalf("Apply: %v", err)
		}
	})
	if !game.ChoiceBlocksTable(g.PendingChoices[0].Kind) {
		t.Fatal("a resolution-time yes/no blocks the table")
	}
}

// TestMayChoiceUndoesAcrossThePrompt is the undo assertion the issue
// asks for: rewinding past the answer puts the question back, and
// answering the restored prompt lands the same way — so the branch is
// not holding a pointer into the game that queued it.
func TestMayChoiceUndoesAcrossThePrompt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	life := me.Life
	source := uuid.New()
	g.WithWriteLock(func() {
		ctx := effects.NewContext(g, &game.StackItem{Controller: me.ID, SourceCardID: source})
		if err := (effects.MayChoice{
			Question: "test — lose 3 life?",
			Then:     mayChoiceTestLoseThree,
		}).Apply(ctx); err != nil {
			t.Fatalf("Apply: %v", err)
		}
	})
	// Undo is Clone + RestoreFrom, the way the engine does it.
	snap := g.Clone()
	effectstest.AnswerMayChoice(t, g, me.ID, true)
	if g.Seats[0].Life != life-3 {
		t.Fatalf("the yes branch ran: life %d → %d", life, g.Seats[0].Life)
	}
	g.RestoreFrom(snap)
	if g.Seats[0].Life != life {
		t.Errorf("undo rewinds the branch: life %d, want %d", g.Seats[0].Life, life)
	}
	c := effectstest.LatestConfirmFor(g, me.ID)
	if c == nil {
		t.Fatalf("undo puts the question back: %+v", g.PendingChoices)
	}
	// The restored prompt is answerable and lands the same way. That
	// is the whole undo-safety claim: the branch resolves against the
	// game it is handed, which after an undo is the restored one.
	if err := g.ResolveConfirm(c.ID, me.ID, true); err != nil {
		t.Fatalf("ResolveConfirm after undo: %v", err)
	}
	if g.Seats[0].Life != life-3 {
		t.Errorf("answering the restored prompt: life %d, want %d", g.Seats[0].Life, life-3)
	}
}

// mayChoiceTestLoseThree is a registered yes — the shape the primitive's
// doc comment asks card files for, and the one that makes the undo test
// mean something: it captures no game and no player pointer, only what it
// reads off the Context it is handed.
var mayChoiceTestLoseThree = effects.MayYes("test/4253-may-choice-lose-three", func(ctx *effects.Context, _ game.ConfirmAnswer) error {
	return ctx.Game.ChangePlayerLifeForEffect(ctx.Source(), ctx.Controller(), -3)
})

// TestMayChoiceDoesNotAskALifePaymentItsChooserCannotMake is #9025: a
// "you may pay N life" whose chooser can't pay N (CR 119.4: a life total
// below the payment; CR 119.8: a player who can't lose life) has one
// answer, so nothing is asked and the no branch runs at once, as for a
// draw limit (#4016). A chooser who can pay, down to exactly 0, is asked.
func TestMayChoiceDoesNotAskALifePaymentItsChooserCannotMake(t *testing.T) {
	for _, tc := range []struct {
		name      string
		life      int
		locked    bool
		wantAsked bool
	}{
		{"life below the payment", 1, false, false},
		{"life exactly the payment", 2, false, true},
		{"plenty of life", 40, false, true},
		{"life total can't change", 40, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			if tc.locked {
				effectstest.PushPermanentForTest(g, me.ID, "Platinum Emperion", effectstest.PlatinumEmperionOracle,
					"Artifact Creature — Golem")
			}
			me.Life = tc.life
			resetMayProbe()
			g.WithWriteLock(func() {
				ctx := effects.NewContext(g, &game.StackItem{Controller: me.ID})
				if err := (effects.MayChoice{
					Question: "test — pay 2 life to do the thing?",
					LifeCost: 2,
					Then:     testMayProbe,
				}).Apply(ctx); err != nil {
					t.Fatalf("Apply: %v", err)
				}
			})
			asked := effectstest.LatestConfirmFor(g, me.ID) != nil
			if asked != tc.wantAsked {
				t.Fatalf("asked = %v, want %v (%+v)", asked, tc.wantAsked, g.PendingChoices)
			}
			if asked {
				if testMayYes != 0 || testMayNo != 0 {
					t.Fatal("no branch runs until the prompt is answered")
				}
				return
			}
			if testMayYes != 0 || testMayNo != 1 {
				t.Errorf("yes ran %d, no ran %d; want the no branch once", testMayYes, testMayNo)
			}
		})
	}
}
