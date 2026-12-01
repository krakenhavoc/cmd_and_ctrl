package game

import (
	"testing"

	"github.com/google/uuid"
)

// regeneration_counter_shield_test.go — #5631: a shield an ability made with
// "When it regenerates this way, put a counter on it" (Skeleton Scavengers,
// Matopi Golem) is its own built-in replacement, so beside a plain shield the
// permanent's controller chooses which one a destruction uses (CR 616.1), and
// only the rider shield announces EventRegenerated Amount 1 (CR 701.19a).

func regenWithCounterRider(t *testing.T, g *Game, id uuid.UUID) {
	t.Helper()
	g.WithWriteLock(func() {
		if err := g.RegenerateWithCounterRiderForEffect(id); err != nil {
			t.Fatalf("RegenerateWithCounterRiderForEffect: %v", err)
		}
	})
}

// regeneratedAmounts lists the Amount of every EventRegenerated of `id`.
func regeneratedAmounts(g *Game, id uuid.UUID) []int {
	var out []int
	for _, ev := range g.Events {
		if ev.Kind == EventRegenerated && ev.CardID == id {
			out = append(out, ev.Amount)
		}
	}
	return out
}

func shieldOrderPrompt(g *Game, chooser uuid.UUID) *PendingChoice {
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == PendingChoiceReplacementOrder && c.Chooser == chooser {
			return c
		}
	}
	return nil
}

// orderShields answers the CR 616 prompt with the shield whose label is
// `first` applied first.
func orderShields(t *testing.T, g *Game, p *PendingChoice, chooser uuid.UUID, first string) {
	t.Helper()
	var head, tail []ReplacementEffectID
	for _, id := range p.ReplacementEffectIDs {
		label, _ := g.ReplacementOptionMetaForEffect(id)
		if label == first {
			head = append(head, id)
		} else {
			tail = append(tail, id)
		}
	}
	if len(head) != 1 || len(tail) != 1 {
		t.Fatalf("prompt options %v: want the two shield kinds", p.ReplacementEffectIDs)
	}
	if err := g.ResolveReplacementOrder(p.ID, chooser, append(head, tail...)); err != nil {
		t.Fatalf("ResolveReplacementOrder: %v", err)
	}
}

// One kind of shield asks nothing: a rider shield alone is spent with the
// rider, two plain shields are one effect (as before #5631).
func TestCounterRiderShieldAloneAsksNothingAndCarriesTheRider(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	id := regenBear(g, me.ID)
	regenWithCounterRider(t, g, id)
	destroy(t, g, id)
	if shieldOrderPrompt(g, me.ID) != nil {
		t.Fatal("one shield asked a CR 616 question")
	}
	if findBattlefieldCard(g, id) == nil {
		t.Fatal("the rider shield did not replace the destruction")
	}
	if got := regeneratedAmounts(g, id); len(got) != 1 || got[0] != 1 {
		t.Fatalf("EventRegenerated amounts %v, want [1]", got)
	}
	c := findBattlefieldCard(g, id)
	if c.RegenerationShields != 0 || c.RegenerationCounterShields != 0 {
		t.Fatalf("shields %d, counter shields %d after the rider shield was used", c.RegenerationShields, c.RegenerationCounterShields)
	}
}

// CR 616.1: a plain shield and a rider shield are two replacements, and the
// controller picks. The plain one picked: no rider, and the rider shield is
// left; the next destruction spends it with the rider.
func TestPlainShieldPickedOverACounterRiderShieldAnnouncesNoRider(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	id := regenBear(g, me.ID)
	regenWithCounterRider(t, g, id)
	regenerate(t, g, id)
	destroy(t, g, id)
	p := shieldOrderPrompt(g, me.ID)
	if p == nil {
		t.Fatal("no CR 616 choice between a plain shield and a rider shield")
	}
	orderShields(t, g, p, me.ID, regenerationShieldReplacement.Label)
	if findBattlefieldCard(g, id) == nil {
		t.Fatal("the plain shield did not replace the destruction")
	}
	if got := regeneratedAmounts(g, id); len(got) != 1 || got[0] != 0 {
		t.Fatalf("EventRegenerated amounts %v, want [0]", got)
	}
	if c := findBattlefieldCard(g, id); c.RegenerationShields != 1 || c.RegenerationCounterShields != 1 {
		t.Fatalf("shields %d, counter shields %d: want the rider shield left", c.RegenerationShields, c.RegenerationCounterShields)
	}
	destroy(t, g, id)
	if shieldOrderPrompt(g, me.ID) != nil {
		t.Fatal("one shield left asked a CR 616 question")
	}
	if got := regeneratedAmounts(g, id); len(got) != 2 || got[1] != 1 {
		t.Fatalf("EventRegenerated amounts %v, want [0 1]", got)
	}
}

// The rider shield picked: the rider fires, the plain shield is left.
func TestCounterRiderShieldPickedOverAPlainShieldAnnouncesTheRider(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	id := regenBear(g, me.ID)
	regenerate(t, g, id)
	regenWithCounterRider(t, g, id)
	destroy(t, g, id)
	p := shieldOrderPrompt(g, me.ID)
	if p == nil {
		t.Fatal("no CR 616 choice between a plain shield and a rider shield")
	}
	orderShields(t, g, p, me.ID, regenerationCounterShieldReplacement.Label)
	if got := regeneratedAmounts(g, id); len(got) != 1 || got[0] != 1 {
		t.Fatalf("EventRegenerated amounts %v, want [1]", got)
	}
	if c := findBattlefieldCard(g, id); c.RegenerationShields != 1 || c.RegenerationCounterShields != 0 {
		t.Fatalf("shields %d, counter shields %d: want the plain shield left", c.RegenerationShields, c.RegenerationCounterShields)
	}
}

// CR 701.19c: "can't be regenerated" gates both built-ins, and neither
// shield is spent.
func TestCantBeRegeneratedIgnoresBothShieldKinds(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	id := regenBear(g, me.ID)
	regenerate(t, g, id)
	regenWithCounterRider(t, g, id)
	destroy(t, g, id, DestroyOptions{CantBeRegenerated: true})
	if shieldOrderPrompt(g, me.ID) != nil {
		t.Fatal("a destruction that can't be regenerated asked which shield")
	}
	if findBattlefieldCard(g, id) != nil {
		t.Fatal("a shield replaced a destruction that can't be regenerated")
	}
}

// Debt of Loyalty's rider rides a plain shield: beside a counter-rider
// shield, picking the plain one spends the gain-control rider.
func TestGainControlRiderRidesThePlainShieldBesideACounterRiderShield(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	id := regenBear(g, opp.ID)
	regenWithCounterRider(t, g, id)
	regenGainingControl(t, g, id, me.ID)
	destroy(t, g, id)
	p := shieldOrderPrompt(g, opp.ID)
	if p == nil {
		t.Fatal("no CR 616 choice for the creature's controller")
	}
	orderShields(t, g, p, opp.ID, regenerationShieldReplacement.Label)
	if got := controllerOf(t, g, id); got != me.ID {
		t.Fatalf("the creature is controlled by %v, want the Debt's controller", got)
	}
	if got := regeneratedAmounts(g, id); len(got) != 1 || got[0] != 0 {
		t.Fatalf("EventRegenerated amounts %v, want [0]", got)
	}
}
