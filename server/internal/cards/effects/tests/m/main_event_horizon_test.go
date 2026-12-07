package testsm

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// main_event_horizon_test.go — S9-12: "As an additional cost to cast this
// spell, choose A through M or N through Z. Destroy each creature whose
// name begins with a letter in the chosen range."

const mainEventHorizonOracle = "9af1c8b1-c60b-4110-b8ba-ee7e4c7d22d1"

func castMainEventHorizon(t *testing.T, g *game.Game, branch *int) error {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.FloatMana(t, g, me, "{C}{C}{C}{W}{W}")
	_, err := effectstest.AvB13Cast(t, g, game.Card{Name: "Main Event Horizon", TypeLine: "Sorcery", ManaCost: "{3}{W}{W}", OracleID: mainEventHorizonOracle},
		game.CastSpellParams{CostBranch: branch, Strict: true})
	return err
}

func TestMainEventHorizonDestroysTheChosenHalfOfTheAlphabet(t *testing.T) {
	for _, tc := range []struct {
		branch       int
		dies, spared []string
	}{
		{0, []string{"Bear", "Mule", "_Ape"}, []string{"Newt", "Zombie"}},
		{1, []string{"Newt", "Zombie"}, []string{"Bear", "Mule", "_Ape"}},
	} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%4]
		for i, n := range []string{"Bear", "Mule", "_Ape", "Newt", "Zombie"} {
			owner := me.ID
			if i%2 == 1 {
				owner = opp.ID
			}
			effectstest.PushVanillaCreature(g, owner, n, 2, 2)
		}
		effectstest.AdvanceToMain(t, g)
		branch := tc.branch
		if err := castMainEventHorizon(t, g, &branch); err != nil {
			t.Fatalf("branch %d refused: %v", tc.branch, err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		for _, n := range tc.dies {
			if effectstest.BattlefieldHasName(g, n) {
				t.Errorf("branch %d: %s should have been destroyed", tc.branch, n)
			}
		}
		for _, n := range tc.spared {
			if !effectstest.BattlefieldHasName(g, n) {
				t.Errorf("branch %d: %s should have survived", tc.branch, n)
			}
		}
	}
}

func TestMainEventHorizonRefusesACastThatChoosesNoRange(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	if err := castMainEventHorizon(t, g, nil); err == nil {
		t.Fatal("a cast that chose no range was accepted")
	}
	bad := 2
	if err := castMainEventHorizon(t, g, &bad); err == nil {
		t.Fatal("a cast naming a third range was accepted")
	}
}
