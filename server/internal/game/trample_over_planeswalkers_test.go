package game

import (
	"testing"

	"github.com/google/uuid"
)

// trample_over_planeswalkers_test.go — #5501, CR 702.19c and 702.19e.
// CR 702.19c: "If that creature is attacking a planeswalker, after lethal
// damage is assigned to all blocking creatures and damage at least equal to
// the loyalty of the planeswalker the creature is attacking is assigned to
// that planeswalker, further excess damage may be assigned as the attacking
// creature's controller chooses among those blocking creatures, that
// planeswalker, and that planeswalker's controller."

// topAttackSetup puts a planeswalker with `loyalty` under Seats[1] and
// attacks it with each of `attackers`.
func topAttackSetup(t *testing.T, g *Game, loyalty int, attackers ...uuid.UUID) uuid.UUID {
	t.Helper()
	pw := pushPlaneswalkerForTest(g, g.Seats[1].ID, "Their Walker", loyalty)
	advanceIntoStep(t, g, StepDeclareAttackers)
	for _, a := range attackers {
		if err := g.DeclareAttacker(a, pw); err != nil {
			t.Fatalf("DeclareAttacker: %v", err)
		}
	}
	advanceIntoStep(t, g, StepDeclareBlockers)
	return pw
}

// CR 702.19c, unblocked: the walker takes its loyalty, its controller the
// rest. Plain trample puts all of it on the walker.
func TestTrampleOverPlaneswalkersUnblockedExcessGoesToTheController(t *testing.T) {
	for _, tc := range []struct {
		kw          string
		wantLife    int
		wantWalker  bool
		description string
	}{
		{KeywordTrampleOverPlaneswalkers, 4, false, "trample over planeswalkers"},
		{"trample", 0, false, "plain trample"},
	} {
		t.Run(tc.description, func(t *testing.T) {
			g := newActiveGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			life := opp.Life
			atk := pushCombatant(t, g, me, "Thrasta", 7, 7, tc.kw)
			pw := topAttackSetup(t, g, 3, atk)
			advanceIntoStep(t, g, StepEndCombat)
			if got := life - opp.Life; got != tc.wantLife {
				t.Errorf("the walker's controller lost %d, want %d", got, tc.wantLife)
			}
			if findBattlefieldCard(g, pw) != nil {
				t.Error("the walker survived 7 damage with 3 loyalty")
			}
		})
	}
}

// The CR 702.19c example: a 1/1 and a 7/7 with trample over planeswalkers
// attack a walker with three loyalty. The 1/1's damage counts toward the
// loyalty, so the 7/7 assigns 2 to the walker and 5 to its controller.
func TestTrampleOverPlaneswalkersCountsOtherAttackersDamage(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	life := opp.Life
	one := pushCombatant(t, g, me, "One", 1, 1)
	big := pushCombatant(t, g, me, "Big", 7, 7, KeywordTrampleOverPlaneswalkers)
	topAttackSetup(t, g, 3, one, big)
	advanceIntoStep(t, g, StepEndCombat)
	if got := life - opp.Life; got != 5 {
		t.Errorf("the walker's controller lost %d, want 5", got)
	}
}

// Blocked by one 2/2: lethal to the blocker, loyalty to the walker, the
// rest to its controller (CR 702.19b then 702.19c).
func TestTrampleOverPlaneswalkersOverASingleBlocker(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	life := opp.Life
	atk := pushCombatant(t, g, me, "Thrasta", 7, 7, KeywordTrampleOverPlaneswalkers)
	bear := pushCombatant(t, g, opp, "Bear", 2, 2)
	pw := topAttackSetup(t, g, 3, atk)
	if err := block(t, g, bear, atk); err != nil {
		t.Fatal(err)
	}
	advanceIntoStep(t, g, StepEndCombat)
	if findBattlefieldCard(g, bear) != nil || findBattlefieldCard(g, pw) != nil {
		t.Error("the blocker or the walker survived")
	}
	if got := life - opp.Life; got != 2 {
		t.Errorf("the walker's controller lost %d, want 2", got)
	}
}

// Two blockers ask the assignment; the trample share past the walker's
// loyalty goes to its controller.
func TestTrampleOverPlaneswalkersThroughTheAssignmentPrompt(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	life := opp.Life
	atk := pushCombatant(t, g, me, "Thrasta", 7, 7, KeywordTrampleOverPlaneswalkers)
	b1 := pushCombatant(t, g, opp, "Servo", 1, 1)
	b2 := pushCombatant(t, g, opp, "Servo", 1, 1)
	pw := topAttackSetup(t, g, 3, atk)
	if err := block(t, g, b1, atk, b2, atk); err != nil {
		t.Fatal(err)
	}
	advanceIntoStep(t, g, StepCombatDamage)
	prompts := openDamageAssignments(g)
	if len(prompts) != 1 {
		t.Fatalf("%d damage_assignment prompts, want 1", len(prompts))
	}
	if f := prompts[0].DamageAssignment; f == nil || !f.AllowTrample || !f.TrampleOverPlaneswalkers {
		t.Fatalf("frame %+v, want trample and trample over planeswalkers", f)
	}
	if err := g.ResolveDamageAssignment(prompts[0].ID, me.ID,
		[]DamageAssignmentEntry{{BlockerID: b1, Amount: 1}, {BlockerID: b2, Amount: 1}}, 5); err != nil {
		t.Fatalf("ResolveDamageAssignment: %v", err)
	}
	if findBattlefieldCard(g, pw) != nil {
		t.Error("the walker survived")
	}
	if got := life - opp.Life; got != 2 {
		t.Errorf("the walker's controller lost %d, want 2", got)
	}
}

// CR 702.19e: the walker it attacks is removed from combat before damage;
// all of a trample over planeswalkers' damage goes to the defending player.
// A plain trampler deals none (CR 506.4c).
func TestTrampleOverPlaneswalkersWalkerRemovedFromCombat(t *testing.T) {
	for _, tc := range []struct {
		kw       string
		wantLife int
	}{
		{KeywordTrampleOverPlaneswalkers, 7},
		{"trample", 0},
	} {
		t.Run(tc.kw, func(t *testing.T) {
			g := newActiveGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			life := opp.Life
			atk := pushCombatant(t, g, me, "Thrasta", 7, 7, tc.kw)
			pw := topAttackSetup(t, g, 3, atk)
			if err := g.MoveCardByID(ZoneRef{Kind: ZoneBattlefield}, ZoneRef{Kind: ZoneGraveyard, Owner: opp.ID}, pw); err != nil {
				t.Fatalf("remove the walker: %v", err)
			}
			advanceIntoStep(t, g, StepEndCombat)
			if got := life - opp.Life; got != tc.wantLife {
				t.Errorf("the defending player lost %d, want %d", got, tc.wantLife)
			}
		})
	}
}

// A trample over planeswalkers attacking a player is trample.
func TestTrampleOverPlaneswalkersAttackingAPlayerIsTrample(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	life := opp.Life
	atk := pushCombatant(t, g, me, "Thrasta", 7, 7, KeywordTrampleOverPlaneswalkers)
	bear := pushCombatant(t, g, opp, "Bear", 2, 2)
	declareAttacks(t, g, atk)
	if err := block(t, g, bear, atk); err != nil {
		t.Fatal(err)
	}
	advanceIntoStep(t, g, StepEndCombat)
	if got := life - opp.Life; got != 5 {
		t.Errorf("the defending player lost %d, want 5", got)
	}
}

// An answered assignment counts the loyalty against the damage the rest
// of the step assigned to the walker, once, as it was assigned (not as it
// was dealt): an unblocked 1/1 and a double-blocked 7/7 trample over
// planeswalkers at a walker with three loyalty — the 1/1 assigns 1, the
// 7/7's five past its blockers put 2 on the walker and 3 on its controller.
func TestTrampleOverPlaneswalkersPromptCountsTheStepOnce(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	life := opp.Life
	one := pushCombatant(t, g, me, "One", 1, 1)
	atk := pushCombatant(t, g, me, "Thrasta", 7, 7, KeywordTrampleOverPlaneswalkers)
	b1 := pushCombatant(t, g, opp, "Servo", 1, 1)
	b2 := pushCombatant(t, g, opp, "Servo", 1, 1)
	pw := topAttackSetup(t, g, 3, one, atk)
	if err := block(t, g, b1, atk, b2, atk); err != nil {
		t.Fatal(err)
	}
	advanceIntoStep(t, g, StepCombatDamage)
	prompts := openDamageAssignments(g)
	if len(prompts) != 1 {
		t.Fatalf("%d damage_assignment prompts, want 1", len(prompts))
	}
	if err := g.ResolveDamageAssignment(prompts[0].ID, me.ID,
		[]DamageAssignmentEntry{{BlockerID: b1, Amount: 1}, {BlockerID: b2, Amount: 1}}, 5); err != nil {
		t.Fatalf("ResolveDamageAssignment: %v", err)
	}
	if findBattlefieldCard(g, pw) != nil {
		t.Error("the walker survived 3 damage with 3 loyalty")
	}
	if got := life - opp.Life; got != 3 {
		t.Errorf("the walker's controller lost %d, want 3", got)
	}
}
