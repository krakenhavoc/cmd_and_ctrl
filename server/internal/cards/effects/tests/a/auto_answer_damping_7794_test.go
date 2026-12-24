package testsa

import (
	"testing"

	"github.com/google/uuid"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// auto_answer_damping_7794_test.go — #7794: a mana production replacement
// that only recolours mana or makes less of it leaves #6804's count exact,
// so a {2} tax its payer can make one mana for is declined for them beside
// Damping Sphere or Hall of Gemstone's colour for the turn, as it is on an
// empty table. Mana Reflection may double the Island, so beside it the tax
// is still asked.

const (
	dampingSphereOracle  = "fd50d76c-7654-47b9-a5b6-d075874e4357"
	manaReflectionOracle = "a3a8a044-283d-443e-bc40-c2f826d70c22"
)

func TestAnUnpayableTaxBesideAManaReplacement(t *testing.T) {
	for _, tc := range []struct {
		name  string
		setup func(g *game.Game, payer, opp *game.Player)
		asked bool
	}{
		{"nothing", func(*game.Game, *game.Player, *game.Player) {}, false},
		{"Damping Sphere", func(g *game.Game, _, opp *game.Player) {
			effectstest.PushPermanentForTest(g, opp.ID, "Damping Sphere", dampingSphereOracle, "Artifact")
		}, false},
		{"Hall of Gemstone's colour", func(g *game.Game, _, opp *game.Player) {
			g.WithWriteLock(func() {
				g.LandsTappedProduceColorThisTurnForEffect(uuid.New(), opp.ID, "W", "Hall of Gemstone — lands tapped for mana produce white mana this turn")
			})
		}, false},
		{"the payer's Mana Reflection", func(g *game.Game, payer, _ *game.Player) {
			effectstest.PushPermanentForTest(g, payer.ID, "Mana Reflection", manaReflectionOracle, "Enchantment")
		}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			effectstest.AdvanceToMain(t, g)
			payer := g.Seats[g.Turn.ActiveSeat]
			opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
			payer.ManaPool = nil
			payer.Hand.Cards, payer.Graveyard.Cards = nil, nil
			effectstest.PushPermanentForTest(g, payer.ID, "Island", "", "Basic Land — Island")
			tc.setup(g, payer, opp)
			g.WithWriteLock(func() {
				if err := g.QueuePayUnlessForEffect(payer.ID, uuid.Nil, "{2}", "Test Study — pay {2}?"); err != nil {
					t.Fatal(err)
				}
			})
			n := effectstest.AutoAnswerAll(t, g)
			open := effectstest.LatestChoiceOfKind(g, game.PendingChoicePayUnless) != nil
			if open != tc.asked || (n == 0) != tc.asked {
				t.Errorf("answered %d, tax open = %v; want asked = %v", n, open, tc.asked)
			}
		})
	}
}
