package game

import (
	"testing"

	"github.com/google/uuid"
)

// layer2_control_recount_test.go pins #9007: a layer-7 static that
// counts the permanents its controller controls (Broodstar, "equal to
// the number of artifacts you control") reads the board AFTER a
// control change, in the same pass that makes the change. Before the
// fix the pass counted every permanent's old controller, wrote the new
// controller afterwards, stored itself as up to date, and the stale
// size lasted until some other change bumped the layer version.

const recountOracle = "test-9007-artifact-counter"

// artifactCountCDAForTest is Broodstar's shape: power and toughness
// equal to the artifacts its controller controls, read off
// Card.Controller as the catalog's counter does.
func artifactCountCDAForTest() StaticAbility {
	return StaticAbility{
		Layer:    Layer7PT,
		SubLayer: SubLayer7A_CDA,
		AppliesTo: func(target *Card, _ *Game, source *Card) bool {
			return target.InstanceID == source.InstanceID
		},
		Apply: func(c *Characteristic, _ *Card, g *Game, source *Card) {
			n := 0
			for i := range g.Battlefield.Cards {
				if a := &g.Battlefield.Cards[i]; a.Controller == source.Controller && a.IsArtifact() {
					n++
				}
			}
			c.Power, c.Toughness = n, n
		},
	}
}

func pushArtifactCounter(g *Game, owner uuid.UUID) uuid.UUID {
	return pushTypedTestCard(g, Card{Name: "Counting Beast", TypeLine: "Creature — Beast",
		OracleID: recountOracle, Owner: owner, Controller: owner})
}

func pushTestArtifact(g *Game, owner uuid.UUID) uuid.UUID {
	return pushTypedTestCard(g, Card{Name: "Rock", TypeLine: "Artifact", Owner: owner, Controller: owner})
}

func withArtifactCounter(t *testing.T) {
	withStaticAbilities(t, func(oracleID string) []StaticAbility {
		if oracleID == recountOracle {
			return []StaticAbility{artifactCountCDAForTest()}
		}
		return nil
	})
}

func inZone(g *Game, z *Zone, id uuid.UUID) bool {
	found := false
	g.ReadSnapshot(func() {
		for _, c := range z.Cards {
			if c.InstanceID == id {
				found = true
			}
		}
	})
	return found
}

// TestStolenArtifactShrinksItsCounterInTheSamePass is the repro: the
// opponent's 1/1 counter is 0/0 as soon as the theft applies, and the
// next state-based check puts it in the graveyard (CR 613, CR 704.5f).
func TestStolenArtifactShrinksItsCounterInTheSamePass(t *testing.T) {
	withArtifactCounter(t)
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	beast := pushArtifactCounter(g, opp.ID)
	rock := pushTestArtifact(g, opp.ID)
	if p, tough := scopedEffectivePT(t, g, beast); p != 1 || tough != 1 {
		t.Fatalf("before the theft: %d/%d, want 1/1", p, tough)
	}

	g.WithWriteLock(func() {
		if !g.GainControlForEffect(uuid.New(), rock, me.ID, IndefiniteDuration(), "test — Hellkite Tyrant") {
			t.Fatal("GainControlForEffect refused the artifact")
		}
	})
	// The state-based check is the first read after the theft, as it
	// is when the Tyrant's trigger resolves: its own recompute must
	// already see the new controller.
	before := g.LayerRecomputeCountForTest()
	g.RunStateChecksForTest()
	if inZone(g, g.Battlefield, beast) {
		t.Fatal("the counter is still on the battlefield after state-based actions; it should be 0/0 (CR 613, CR 704.5f)")
	}
	if got := controllerOfCard(t, g, rock); got != me.ID {
		t.Errorf("the artifact is controlled by %s, want %s", got, me.ID)
	}
	// It settles: a bounded number of passes, then clean reads.
	mid := g.LayerRecomputeCountForTest()
	if mid-before > 4 {
		t.Errorf("the check after the theft ran %d recomputes", mid-before)
	}
	_ = controllerOfCard(t, g, rock)
	if got := g.LayerRecomputeCountForTest(); got != mid {
		t.Errorf("a clean read ran %d more passes; the pass with a control change did not settle", got-mid)
	}
}

// TestThievesCounterGrowsAndReturnedArtifactRestoresIt is the other two
// halves of the done-when: the thief's own counter is bigger at once,
// and when the control effect ends both sizes go back in the same pass.
func TestThievesCounterGrowsAndReturnedArtifactRestoresIt(t *testing.T) {
	withArtifactCounter(t)
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine := pushArtifactCounter(g, me.ID)
	pushTestArtifact(g, me.ID)
	theirs := pushArtifactCounter(g, opp.ID)
	pushTestArtifact(g, opp.ID)
	rock := pushTestArtifact(g, opp.ID)

	g.WithWriteLock(func() {
		if !g.GainControlForEffect(uuid.New(), rock, me.ID, g.UntilEndOfTurnDuration(), "test — Act of Treason") {
			t.Fatal("GainControlForEffect refused the artifact")
		}
	})
	if p, _ := scopedEffectivePT(t, g, mine); p != 2 {
		t.Errorf("thief's counter after the theft: power %d, want 2", p)
	}
	if p, _ := scopedEffectivePT(t, g, theirs); p != 1 {
		t.Errorf("victim's counter after the theft: power %d, want 1", p)
	}

	advancePastScopedCleanup(t, g)
	if got := controllerOfCard(t, g, rock); got != opp.ID {
		t.Fatalf("after cleanup the artifact is controlled by %s, want %s", got, opp.ID)
	}
	if p, _ := scopedEffectivePT(t, g, mine); p != 1 {
		t.Errorf("thief's counter after the artifact went back: power %d, want 1", p)
	}
	if p, _ := scopedEffectivePT(t, g, theirs); p != 2 {
		t.Errorf("victim's counter after the artifact went back: power %d, want 2", p)
	}
}
