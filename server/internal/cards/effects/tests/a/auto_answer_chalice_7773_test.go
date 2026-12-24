package testsa

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// auto_answer_chalice_7773_test.go — #7773 with the real card: an
// Everflowing Chalice with no charge counters adds nothing, so beside it
// an unpayable Rhystic Study tax is declined for the caster (#6804); with
// a charge counter it pays {1}, and the tax is asked.

const everflowingChaliceOracle = "0a79237e-0811-4a8a-bd4d-db3ca91bff22"

func TestAutoAnswerRhysticStudyBesideAnEmptyChalice(t *testing.T) {
	for _, charge := range []int{0, 1} {
		g := effectstest.NewCatalogGame(t)
		caster := g.Seats[0]
		rhysticTaxOpen(t, g)
		caster.ManaPool = nil
		chalice := effectstest.PushPermanentForTest(g, caster.ID, "Everflowing Chalice", everflowingChaliceOracle, "Artifact")
		for i := range g.Battlefield.Cards {
			if c := &g.Battlefield.Cards[i]; c.InstanceID == chalice && charge > 0 {
				c.Counters = map[string]int{game.CounterCharge: charge}
			}
		}
		n := effectstest.AutoAnswerAll(t, g)
		if want := map[int]int{0: 1, 1: 0}[charge]; n != want {
			t.Fatalf("%d charge counters: answered %d, want %d", charge, n, want)
		}
		if open := effectstest.LatestChoiceOfKind(g, game.PendingChoicePayUnless) != nil; open != (charge > 0) {
			t.Errorf("%d charge counters: tax open = %v", charge, open)
		}
	}
}
