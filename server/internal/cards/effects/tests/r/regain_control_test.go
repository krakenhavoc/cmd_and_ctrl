package testsr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// regain_control_test.go: "each player gains control of all creatures they
// own" also reaches a creature its owner controls only for the moment. The
// effect has no duration (CR 611.2a) and the latest timestamp (CR 613.7),
// so an older theft doesn't take the creature back as the borrowing ends.

const regainHomewardPath = "cb8ec2e4-8223-4172-8f2c-37c918a573fa"

func regainHomeward(t *testing.T, g *game.Game, path uuid.UUID) {
	t.Helper()
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == path {
				g.Battlefield.Cards[i].Tapped = false
			}
		}
	})
	if err := g.ActivateCatalogAbility(g.Seats[0].ID, path, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("Homeward Path: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

func TestHomewardPathKeepsACreatureItsOwnerHadOnlyBorrowedBack(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bear := effectstest.CtrlPushCreature(g, me.ID, "Bear")
	g.WithWriteLock(func() {
		g.GainControlForEffect(uuid.New(), bear, opp.ID, game.IndefiniteDuration(), "stolen for good")
	})
	if got := effectstest.ControllerOf(t, g, bear); got != opp.ID {
		t.Fatalf("not stolen: controller %v", got)
	}
	path := effectstest.PushCatalogPermanent(g, me.ID, "Homeward Path", "Land", regainHomewardPath, false)
	effectstest.AdvanceToMain(t, g)
	effectstest.CastCatalogSpell(t, g, "Act of Treason", "Sorcery", "9d08af23-9f4a-4097-9abc-3b17475ab744", []game.TargetRef{{Kind: game.TargetCard, ID: bear}})
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.ControllerOf(t, g, bear); got != me.ID {
		t.Fatalf("not borrowed back: controller %v", got)
	}
	regainHomeward(t, g, path)
	effectstest.AdvanceToNextSeatsTurn(t, g)
	if got := effectstest.ControllerOf(t, g, bear); got != me.ID {
		t.Error("the creature went back to the thief at cleanup, after Homeward Path gave it to its owner")
	}
}

// The cost in an ordinary game: a creature nobody took gets no lasting
// effect, and one that was given back gets one, however often the Path is
// used.
func TestHomewardPathLeavesNothingOnCreaturesThatAreSafelyHome(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.CtrlPushCreature(g, me.ID, "Mine")
	effectstest.CtrlPushCreature(g, opp.ID, "Theirs")
	path := effectstest.PushCatalogPermanent(g, me.ID, "Homeward Path", "Land", regainHomewardPath, false)
	effectstest.AdvanceToMain(t, g)
	regainHomeward(t, g, path)
	if n := len(g.ScopedEffects); n != 0 {
		t.Errorf("%d lasting effects on creatures nobody ever took, want 0", n)
	}
	stolen := effectstest.CtrlPushCreature(g, me.ID, "Stolen")
	g.WithWriteLock(func() {
		g.GainControlForEffect(uuid.New(), stolen, opp.ID, game.IndefiniteDuration(), "stolen for good")
	})
	for i := 0; i < 3; i++ {
		regainHomeward(t, g, path)
		if n := len(g.ScopedEffects); n != 2 {
			t.Errorf("use %d: %d lasting effects, want the theft and one return", i+1, n)
		}
	}
	if got := effectstest.ControllerOf(t, g, stolen); got != me.ID {
		t.Errorf("the stolen creature did not go home: controller %v", got)
	}
}
