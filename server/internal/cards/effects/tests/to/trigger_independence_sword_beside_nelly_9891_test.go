package teststo

import (
	"testing"

	"github.com/google/uuid"
)

// trigger_independence_sword_beside_nelly_9891_test.go — #9891's last pair
// (data147 seed 14710200 round 6, 14712101 rounds 6 to 9): Sword of the
// Animist's search beside Nelly Borca's "suspect target creature, then
// goad all suspected creatures", with Tesak's attack mana. Sword's search
// is declared (FootprintMaySearchBasicLandTapped) and so is Nelly's step
// (FootprintSuspectTargetsGoadSuspected, #8686). A tapped basic land
// entering is no creature, and neither reads the other's objects, so the
// batch goes on the stack without a prompt.
func TestSwordOfTheAnimistBesideNellyBorcaDoesNotAsk(t *testing.T) {
	t9891Opp = true
	defer func() { t9891Opp, t9891Pick = false, uuid.Nil }()
	g, me, forest, first := t9891Attack(t, false, [2]string{"Nelly Borca, Impulsive Accuser", "Legendary Creature — Human Detective"})
	if first != nil {
		t.Fatalf("Sword of the Animist beside Nelly Borca and Tesak asked: %q", first.TriggerOrderWhy)
	}
	c, ok := g.LookupCardForEffect(forest)
	if !ok || c.Controller != me.ID || !c.Tapped {
		t.Errorf("the Forest: on the battlefield %v, tapped %v, want it there under me, tapped", ok, ok && c.Tapped)
	}
	suspected := 0
	for _, b := range g.Battlefield.Cards {
		if b.Suspected {
			suspected++
		}
	}
	if suspected != 1 {
		t.Errorf("%d suspected creatures, want Nelly's one target, the opponent's Bear", suspected)
	}
}
