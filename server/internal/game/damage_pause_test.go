package game

import (
	"testing"

	"github.com/google/uuid"
)

// damage_pause_test.go — #7572: while a combat damage event waits on its
// CR 616 order prompt, no state-based action runs and no trigger goes on
// the stack (CR 510.2, CR 704.3).

// pausedDamageBoard is a combat where the damage to `big` is paused on an
// order prompt, and both 1/1 combatants have dealt each other lethal
// damage in the same step. The attackers are seat 0's, the blockers
// seat 1's.
func pausedDamageBoard(t *testing.T) (g *Game, attacker, blocker, big uuid.UUID) {
	t.Helper()
	g = newActiveGameWithSeats(t, 3)
	atk, def := g.Seats[0], g.Seats[1]
	attacker = pushCombatant(t, g, atk, "Attacker", 1, 1)
	hitter := pushCombatant(t, g, atk, "Hitter", 4, 9)
	blocker = pushCombatant(t, g, def, "Blocker", 1, 1)
	big = pushCombatant(t, g, def, "Big", 0, 14)
	g.WithWriteLock(func() {
		for _, r := range []struct {
			label string
			apply func(int) int
		}{{"Double", func(n int) int { return n * 2 }}, {"Plus 2", func(n int) int { return n + 2 }}} {
			g.RegisterReplacementForTest(ReplacementEffect{
				Watches: []EventKind{EventDealDamage},
				AppliesTo: func(ev *ReplacementEvent, _ *Game, _ *Card) bool {
					return ev.Kind == RepEventDamage && ev.DamageTarget == big
				},
				Replace: func(ev *ReplacementEvent, _ *Game, _ *Card) error {
					ev.DamageAmount = r.apply(ev.DamageAmount)
					return nil
				},
				Label: r.label,
			})
		}
	})
	declareCombat(t, g, []uuid.UUID{attacker, hitter}, map[uuid.UUID]uuid.UUID{blocker: attacker, big: hitter})
	return g, attacker, blocker, big
}

func TestNothingDiesWhileCombatDamageWaitsOnItsOrder(t *testing.T) {
	g, attacker, blocker, big := pausedDamageBoard(t)
	prompt := pendingOfKind(t, g, PendingChoiceReplacementOrder)
	for _, id := range []uuid.UUID{attacker, blocker} {
		if got := damageOn(g, id); got != 1 {
			t.Fatalf("a 1/1 has %d damage (-1 = gone) while the prompt is open, want 1 and still there", got)
		}
	}
	// (4 * 2) + 2 or (4 + 2) * 2, by the order offered.
	if err := g.ResolveReplacementOrder(prompt.ID, prompt.Chooser, prompt.ReplacementEffectIDs); err != nil {
		t.Fatal(err)
	}
	if got := damageOn(g, big); got != 10 {
		t.Errorf("the paused event dealt %d, want 10", got)
	}
	for _, id := range []uuid.UUID{attacker, blocker} {
		if findBattlefieldCard(g, id) != nil {
			t.Error("a 1/1 dealt lethal damage survived the answer")
		}
	}
}

// The chooser leaves with the prompt open: the boundary it held still runs.
func TestAPausedDamageHoldEndsWhenTheChooserLeaves(t *testing.T) {
	g, attacker, _, _ := pausedDamageBoard(t)
	prompt := pendingOfKind(t, g, PendingChoiceReplacementOrder)
	if err := g.Concede(prompt.Chooser); err != nil {
		t.Fatal(err)
	}
	if findBattlefieldCard(g, attacker) != nil {
		t.Error("the attacker survived lethal damage after the chooser left")
	}
}
