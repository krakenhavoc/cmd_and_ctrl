package game

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

// cant_become_tapped_test.go — S82 seam S11-06, ModCantBecomeTapped (Ood
// Sphere): a held creature pays no tap cost and no effect taps it, but
// declaring it as an attacker still taps it (CR 508.1f), and the hold ends
// with its duration and with the object (CR 400.7).

func holdUntappable(t *testing.T, g *Game, controller *Player, ids ...uuid.UUID) {
	t.Helper()
	var ok bool
	g.WithWriteLock(func() {
		ok = g.CantBecomeTappedForEffect(uuid.Nil, controller.ID, ids, g.UntilYourNextTurnDuration(controller.ID), "test — can't become tapped")
	})
	if !ok {
		t.Fatal("CantBecomeTappedForEffect wrote no record")
	}
}

func heldCardTapped(g *Game, id uuid.UUID) bool {
	var tapped bool
	g.ReadSnapshot(func() {
		if c := findBattlefieldCard(g, id); c != nil {
			tapped = c.Tapped
		}
	})
	return tapped
}

func TestCantBecomeTappedRefusesCostsAndEffectsButNotAttacking(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	advanceToMain(t, g)
	held := pushCombatant(t, g, opp, "Held", 2, 2)
	free := pushCombatant(t, g, opp, "Free", 2, 2)
	holdUntappable(t, g, me, held)

	g.WithWriteLock(func() {
		heldCard := findBattlefieldCard(g, held)
		if g.tappableLocked(heldCard) {
			t.Error("a held creature is tappable for a cost")
		}
		if !g.tappableLocked(findBattlefieldCard(g, free)) {
			t.Error("an unheld untapped creature is not tappable")
		}
		if err := g.refuseCantBecomeTappedLocked([]uuid.UUID{free}, []uuid.UUID{held}); !errors.Is(err, ErrCantBecomeTapped) || !errors.Is(err, ErrAlreadyTapped) {
			t.Errorf("a payment tapping the held creature: got %v", err)
		}
		if err := g.refuseCantBecomeTappedLocked([]uuid.UUID{free}); err != nil {
			t.Errorf("a payment tapping only the free creature: %v", err)
		}
		if !g.manaSourceTappedOut(heldCard, &ManaAbilityShape{TapCost: true}) {
			t.Error("a held creature's {T} mana ability is not tapped out")
		}
		if g.manaSourceTappedOut(heldCard, &ManaAbilityShape{SacrificeCost: true}) {
			t.Error("a held creature's sacrifice-only mana ability is tapped out")
		}
		if err := g.TapTargetForEffect(held); err != nil {
			t.Errorf("TapTargetForEffect: %v", err)
		}
		if err := g.TapTargetForEffect(free); err != nil {
			t.Errorf("TapTargetForEffect: %v", err)
		}
	})
	if heldCardTapped(g, held) {
		t.Error("an effect tapped a creature that can't become tapped")
	}
	if !heldCardTapped(g, free) {
		t.Error("an effect did not tap an unheld creature")
	}

	// The opponent's turn: declaring the held creature as an attacker taps
	// it all the same.
	advanceToStepOfSeat(t, g, 1, StepDeclareAttackers)
	if err := g.DeclareAttacker(held, me.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	if !heldCardTapped(g, held) {
		t.Error("declaring the held creature as an attacker did not tap it")
	}
}

func TestCantBecomeTappedEndsWithItsDurationAndTheObject(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	advanceToMain(t, g)
	held := pushCombatant(t, g, opp, "Held", 2, 2)
	holdUntappable(t, g, me, held)

	advanceToStepOfSeat(t, g, 1, StepPrecombatMain)
	var still bool
	g.ReadSnapshot(func() { still = g.CantBecomeTappedByIDLocked(held) })
	if !still {
		t.Fatal("the hold ended before its controller's next turn")
	}
	advanceToStepOfSeat(t, g, 0, StepPrecombatMain)
	g.ReadSnapshot(func() { still = g.CantBecomeTappedByIDLocked(held) })
	if still {
		t.Fatal("the hold outlasted its controller's next turn")
	}

	// A new object is free (CR 400.7).
	other := pushCombatant(t, g, opp, "Other", 2, 2)
	holdUntappable(t, g, me, other)
	g.WithWriteLock(func() {
		findBattlefieldCard(g, other).ObjectEpoch++
		if g.CantBecomeTappedByIDLocked(other) {
			t.Error("the hold followed the card to a new object")
		}
	})
	if p := cantBecomeTappedModProblem(Mod{Kind: ModCantBecomeTapped}); p == "" {
		t.Error("a record naming no permanent passed the check")
	}
}
