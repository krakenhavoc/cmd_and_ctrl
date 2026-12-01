package testsi

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// johan_test.go — S82 seam "attack-without-tapping" (#5458): Johan (LEG,
// #5639), driven through the engine, including the clause it was skipped
// for: "attacking doesn't cause creatures you control to tap this combat
// if Johan is untapped."

const johanOracle = "ad33ada7-4f89-4cab-88db-1f4d024baa36"

// johanAtCombat puts Johan and a Bear under seat 0, advances to the
// beginning of combat, resolves Johan's trigger and answers it.
func johanAtCombat(t *testing.T, g *game.Game, yes bool) (johan, bear uuid.UUID) {
	t.Helper()
	me := g.Seats[0]
	johan = effectstest.PushCatalogPermanent(g, me.ID, "Johan", "Legendary Creature — Human Wizard", johanOracle, false)
	bear = effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.LatestConfirmFor(g, me.ID)
	if c == nil {
		t.Fatal("Johan's trigger did not ask")
	}
	if err := g.ResolveConfirm(c.ID, me.ID, yes); err != nil {
		t.Fatalf("ResolveConfirm: %v", err)
	}
	return johan, bear
}

func johanTapped(g *game.Game, id uuid.UUID) bool {
	c := effectstest.FindBattlefieldCardForTest(g, id)
	return c != nil && c.Tapped
}

// Yes: your attackers don't tap this combat, they don't gain vigilance,
// and Johan can't attack.
func TestJohanAttackersDontTapWhileJohanIsUntapped(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	johan, bear := johanAtCombat(t, g, true)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(johan, opp.ID); err == nil {
		t.Fatal("Johan attacked after gaining \"Johan can't attack\"")
	}
	if err := g.DeclareAttacker(bear, opp.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	if johanTapped(g, bear) {
		t.Fatal("the Bear tapped to attack")
	}
	if c := effectstest.FindBattlefieldCardForTest(g, bear); game.HasKeyword(c, "vigilance") {
		t.Fatal("the Bear gained vigilance")
	}
}

// No: attacking taps as usual, and Johan may attack.
func TestJohanDeclinedChangesNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	johan, bear := johanAtCombat(t, g, false)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(bear, opp.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	if err := g.DeclareAttacker(johan, opp.ID); err != nil {
		t.Fatalf("Johan could not attack after a no: %v", err)
	}
	if !johanTapped(g, bear) || !johanTapped(g, johan) {
		t.Fatal("attackers stayed untapped after a no")
	}
}

// "If Johan is untapped": tapped by the time attackers are declared, Johan
// covers nothing.
func TestJohanTappedBeforeAttacksCoversNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	johan, bear := johanAtCombat(t, g, true)
	effectstest.FindBattlefieldCardForTest(g, johan).Tapped = true
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(bear, opp.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	if !johanTapped(g, bear) {
		t.Fatal("the Bear stayed untapped while Johan was tapped")
	}
}

// "This combat": the next turn's combat is not covered unless Johan's
// trigger is answered again.
func TestJohanLastsOnlyThisCombat(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	_, bear := johanAtCombat(t, g, true)
	effectstest.AdvanceTo(t, g, game.StepPostcombatMain)
	var covered bool
	g.WithWriteLock(func() { covered = g.AttackingDoesntTapForEffect(effectstest.FindBattlefieldCardForTest(g, bear)) })
	if covered {
		t.Fatal("the effect outlived its combat")
	}
}

// The trigger is on your turn only: an opponent's beginning of combat
// asks nothing.
func TestJohanTriggersOnlyOnYourTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	effectstest.PushCatalogPermanent(g, opp.ID, "Johan", "Legendary Creature — Human Wizard", johanOracle, false)
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestConfirmFor(g, opp.ID) != nil {
		t.Fatal("Johan asked on an opponent's turn")
	}
}
