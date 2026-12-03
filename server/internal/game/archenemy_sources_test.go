package game

import (
	"testing"

	"github.com/google/uuid"
)

// archenemy_sources_test.go — the f214 additions to ADR 0231's seam: a
// face-up scheme's untap-step restriction is read from the command zone,
// the chosen player stored on a scheme, and its reset when the scheme is
// set in motion again.

func TestAFaceUpSchemesUntapRestrictionHolds(t *testing.T) {
	resolved := 0
	cards := testSchemes(11)
	ongoing := testScheme("Holding Plot", true)
	cards = append(cards, ongoing)
	g, arch := archenemyGameSeats(t, cards, &resolved, 3)
	opp := g.Seats[(arch.Seat+1)%3]
	rock := pushTappedPermanent(g, opp.ID, "Rock", "plain-rock", "Artifact", true)
	withCatalogUntapStepRestrictions(t, func(key string) []UntapStepRestriction {
		if key != ongoing.OracleID {
			return nil
		}
		return []UntapStepRestriction{{Restricts: func(target *Card, _ *Game, source *Card) bool {
			return source.ChosenPlayer != uuid.Nil && target.Controller == source.ChosenPlayer
		}}}
	})
	var id uuid.UUID
	g.WithWriteLock(func() {
		for _, c := range arch.SchemeDeck.Cards {
			if c.OracleID == ongoing.OracleID {
				id = c.InstanceID
			}
		}
		c, _ := arch.SchemeDeck.Remove(id)
		arch.SchemeDeck.PushTop(c)
		g.SetSchemeInMotionForEffect(arch.ID)
	})
	// Nobody chosen yet: it holds nothing.
	g.WithWriteLock(func() { g.performUntapStepLocked(opp.Seat) })
	if cardByIDForUntapTest(g, rock).Tapped {
		t.Fatal("a scheme with no chosen player held a permanent")
	}
	g.WithWriteLock(func() {
		cardByIDForUntapTest(g, rock).Tapped = true
		if !g.SetSchemeChosenPlayerForEffect(id, opp.ID) {
			t.Fatal("the chosen player was not recorded on the face-up scheme")
		}
		g.performUntapStepLocked(opp.Seat)
	})
	if !cardByIDForUntapTest(g, rock).Tapped {
		t.Fatal("the face-up scheme's untap restriction did not hold the chosen player's permanent")
	}
	// Abandoned, then set in motion again: a new object, nothing chosen.
	g.WithWriteLock(func() {
		g.AbandonSchemeForEffect(id)
		if g.SetSchemeChosenPlayerForEffect(id, opp.ID) {
			t.Error("a face-down scheme took a chosen player")
		}
		c, _ := arch.SchemeDeck.Remove(id)
		c.ChosenPlayer = opp.ID // a stale value must not survive
		arch.SchemeDeck.PushTop(c)
		g.SetSchemeInMotionForEffect(arch.ID)
		g.performUntapStepLocked(opp.Seat)
	})
	if c, ok := g.FaceUpSchemeForEffect(id); !ok || c.ChosenPlayer != uuid.Nil {
		t.Error("a scheme set in motion again kept a chosen player")
	}
	if cardByIDForUntapTest(g, rock).Tapped {
		t.Error("the scheme set in motion again held a permanent with nobody chosen")
	}
}

func TestCantAttackUntilTurnOfEndsOnThatPlayersTurn(t *testing.T) {
	resolved := 0
	g, arch := archenemyGameSeats(t, testSchemes(12), &resolved, 3)
	a, b := g.Seats[(arch.Seat+1)%3], g.Seats[(arch.Seat+2)%3]
	g.WithWriteLock(func() {
		g.GrantCantAttackPlayerUntilTurnOfForEffect(a.ID, b.ID, arch.ID, "test", uuid.Nil)
	})
	if !g.playerHasCantAttackGrantLocked(a.ID) {
		t.Fatal("no grant written")
	}
	got := a.Statics[len(a.Statics)-1]
	if !got.Duration.Equal(g.UntilYourNextTurnDuration(arch.ID)) || got.CantAttack.Protected != b.ID {
		t.Errorf("grant %+v, want b protected until the archenemy's next turn", got)
	}
}
