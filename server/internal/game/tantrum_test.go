package game

import (
	"testing"

	"github.com/google/uuid"
)

// tantrumBlock declares the attacker against seat 1 and blocks it with
// the tantrum blocker, leaving the cursor in declare blockers.
func tantrumBlock(t *testing.T, g *Game, attacker, blocker uuid.UUID) {
	t.Helper()
	declareAttacks(t, g, attacker)
	if err := g.DeclareBlocker(blocker, attacker); err != nil {
		t.Fatalf("DeclareBlocker: %v", err)
	}
	finishPendingBlockDeclarations(t, g)
}

// A blocker with tantrum assigns lethal damage to the attacker it
// blocks and the rest to the attacking player (CR 702.19b, turned
// round).
func TestTantrumBlockerAssignsTheExcessToTheAttackingPlayer(t *testing.T) {
	g := newActiveGame(t)
	atk, def := g.Seats[0], g.Seats[1]
	bear := pushDamageStepCreature(g, atk, "Bear", 2, 2)
	brute := pushDamageStepCreature(g, def, "Brute", 5, 5, KeywordTantrum)
	tantrumBlock(t, g, bear, brute)
	passUntilStep(t, g, StepCombatDamage)
	if got := StartingLife - atk.Life; got != 3 {
		t.Errorf("the attacking player lost %d, want 3 (5 power, 2 lethal)", got)
	}
}

// With deathtouch, 1 damage is lethal.
func TestTantrumBlockerWithDeathtouchNeedsOnlyOne(t *testing.T) {
	g := newActiveGame(t)
	atk, def := g.Seats[0], g.Seats[1]
	giant := pushDamageStepCreature(g, atk, "Giant", 4, 4)
	asp := pushDamageStepCreature(g, def, "Asp", 3, 3, KeywordTantrum, "deathtouch")
	tantrumBlock(t, g, giant, asp)
	passUntilStep(t, g, StepCombatDamage)
	if got := StartingLife - atk.Life; got != 2 {
		t.Errorf("the attacking player lost %d, want 2 (3 power, 1 lethal with deathtouch)", got)
	}
}

// The CR 702.19d analogue: a tantrum blocker whose attacker left combat
// assigns all its damage to the attacking player; a blocker without
// tantrum assigns none (CR 510.1d).
func TestTantrumBlockerWhoseAttackerLeftHitsTheAttackingPlayer(t *testing.T) {
	for _, tc := range []struct {
		keywords []string
		want     int
	}{{[]string{KeywordTantrum}, 3}, {nil, 0}} {
		g := newActiveGame(t)
		atk, def := g.Seats[0], g.Seats[1]
		bear := pushDamageStepCreature(g, atk, "Bear", 2, 2)
		brute := pushDamageStepCreature(g, def, "Brute", 3, 3, tc.keywords...)
		tantrumBlock(t, g, bear, brute)
		if err := g.MoveCardByID(ZoneRef{Kind: ZoneBattlefield}, ZoneRef{Kind: ZoneGraveyard, Owner: atk.ID}, bear); err != nil {
			t.Fatalf("move the attacker away: %v", err)
		}
		passUntilStep(t, g, StepCombatDamage)
		if got := StartingLife - atk.Life; got != tc.want {
			t.Errorf("keywords %v: the attacking player lost %d, want %d", tc.keywords, got, tc.want)
		}
	}
}
