package testsm

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mise (S82 gap8 g024, seam S8-12): choose a nonland card name, reveal the
// top card, draw three on a hit.

const miseOracle = "ee8de564-9c46-437e-92e6-829f002e181d"

func TestMiseIsFull(t *testing.T) {
	spec, ok := effects.Lookup(miseOracle)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec = %+v", spec)
	}
}

func TestMiseNamesANonlandCardAndDrawsThreeOnAHit(t *testing.T) {
	effectstest.InstallOracleFacts(t, effectstest.FakeOracleFacts{
		"sol": {Name: "Sol Ring"},
		"mox": {Name: "Mox Pearl"},
		"for": {Name: "Forest", Land: true},
	})
	for _, hit := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		effectstest.Msc18Library(me, 8)
		g.WithWriteLock(func() {
			me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Sol Ring", TypeLine: "Artifact", ManaCost: "{1}", Owner: me.ID, Controller: me.ID})
		})
		effectstest.CastCatalogSpell(t, g, "Mise", "Instant", miseOracle, nil)
		effectstest.PassPriorityAroundTable(t, g)
		c := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceCardName, me.ID)
		if c == nil || !c.NonlandCardName {
			t.Fatalf("no nonland card-name prompt: %+v", c)
		}
		// A land card's name is refused and the prompt stays open.
		if err := g.ResolveCardNameChoice(c.ID, me.ID, "Forest"); !errors.Is(err, game.ErrInvalidParam) {
			t.Fatalf("Forest: err = %v, want ErrInvalidParam", err)
		}
		hand := me.Hand.Size()
		name := "Mox Pearl"
		if hit {
			name = "sol ring"
		}
		if err := g.ResolveCardNameChoice(c.ID, me.ID, name); err != nil {
			t.Fatalf("ResolveCardNameChoice: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		drew := me.Hand.Size() - hand
		if hit && drew != 3 {
			t.Errorf("hit: drew %d, want 3", drew)
		}
		if !hit && drew != 0 {
			t.Errorf("miss: drew %d, want 0", drew)
		}
	}
}
