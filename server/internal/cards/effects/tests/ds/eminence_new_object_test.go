package testsds

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// eminence_new_object_test.go — an eminence trigger from the battlefield
// whose commander dies in response and goes back to the command zone does
// nothing: the card there is a new object (CR 400.7, and the 2017-08-25
// rulings on Edgar Markov, Inalla and Arahbo).

// commanderDiesToCommandZone destroys the commander and takes its owner's
// CR 903.9a offer.
func commanderDiesToCommandZone(t *testing.T, g *game.Game, owner *game.Player, id uuid.UUID) {
	t.Helper()
	effectstest.DestroyNow(t, g, id)
	effectstest.AnswerCommanderReturn(t, g, owner.ID, true)
	if !owner.Command.Contains(id) {
		t.Fatal("the commander is not in the command zone")
	}
}

// Edgar Markov: the Do half of the wrapper (CondEminence).
func TestEdgarMarkovDyingInResponseMakesNoVampire(t *testing.T) {
	for _, dies := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		edgar := edgarCard(me)
		effectstest.PushBattlefieldCardWithTimestamp(g, edgar)

		effectstest.CastCatalogSpell(t, g, "Vampire Bat", "Creature — Vampire Bat", "", nil)
		if n := effectstest.TriggersOnStackFrom(g, edgar.InstanceID); n != 1 {
			t.Fatalf("Edgar triggered %d times, want 1", n)
		}
		want := 1
		if dies {
			commanderDiesToCommandZone(t, g, me, edgar.InstanceID)
			want = 0
		}
		effectstest.PassPriorityAroundTable(t, g)
		if n := vampireTokens(g); n != want {
			t.Errorf("Edgar died in response: %v, %d Vampire tokens, want %d", dies, n, want)
		}
	}
}

// Arahbo: a hand-written body, the wrapper's other half.
func TestArahboDyingInResponsePumpsNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	arahbo := game.Card{
		InstanceID: uuid.New(), Name: "Arahbo, Roar of the World", TypeLine: "Legendary Creature — Cat Avatar",
		OracleID: arahboOracle, IsCommander: true, Owner: me.ID, Controller: me.ID, Power: 5, Toughness: 5,
	}
	effectstest.PushBattlefieldCardWithTimestamp(g, arahbo)
	cat := effectstest.B12Push(g, me.ID, "Cat", "Creature — Cat", "", 2, 2)

	effectstest.AdvanceToStepInTurn(t, g, game.StepBeginCombat)
	if err := effectstest.SgAnswerTargets(t, g, cat); err != nil {
		t.Fatalf("target: %v", err)
	}
	commanderDiesToCommandZone(t, g, me, arahbo.InstanceID)
	effectstest.PassPriorityAroundTable(t, g)
	if p, th := effectstest.RfPT(t, g, cat); p != 2 || th != 2 {
		t.Errorf("Cat P/T = %d/%d, want 2/2", p, th)
	}
}
