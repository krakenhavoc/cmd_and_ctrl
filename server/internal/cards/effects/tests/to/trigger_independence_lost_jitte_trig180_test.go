package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_lost_jitte_trig180_test.go — #10049: Lost Jitte's
// "put a charge counter on Lost Jitte" beside Sword of Fire and Ice on the
// same creature asked for an order (trig154's audit, seed 154105 T8). The
// row was a closure ("can't yet compare"), and once declared it asked
// "changes the rules": a write to an attached Equipment was read as a
// rules change, because moving it would unattach it. A counter can't move
// it, and nothing the Sword's damage or draw does reads a charge counter.

const (
	t180LostJitteOracle     = "a9d72f78-2ab5-4e2e-ab7b-ef875e0a0609"
	t180UmezawasJitteOracle = "1da10d5c-36a8-473f-a5d4-782ad61d8057"
)

func t180Charge(g *game.Game, id uuid.UUID) int {
	n := 0
	g.WithWriteLock(func() {
		if c, ok := g.LookupCardForEffect(id); ok {
			n = c.Counters["charge"]
		}
	})
	return n
}

// The Jitte's charge counter beside Fire and Ice's damage and draw, both on
// one Knight hitting a player: no prompt, and each resolves. Umezawa's
// Jitte's two counters are the same shape.
func TestLostJitteBesideFireAndIceDoesNotAsk(t *testing.T) {
	for _, c := range []struct {
		name, oracle string
		charge       int
	}{
		{"Lost Jitte", t180LostJitteOracle, 1},
		{"Umezawa's Jitte", t180UmezawasJitteOracle, 2},
	} {
		t.Run(c.name, func(t *testing.T) { t180JitteBesideFireAndIce(t, c.name, c.oracle, c.charge) })
	}
}

func t180JitteBesideFireAndIce(t *testing.T, name, oracle string, charge int) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	me.TriggerOrder = game.TriggerOrderWhenItMatters
	knight := effectstest.PushVanillaCreature(g, me.ID, "Knight", 2, 2)
	jitte := effectstest.SeedEquipment(g, me.ID, name, oracle)
	effectstest.NcdAttach(t, g, jitte, knight)
	effectstest.NcdAttach(t, g, effectstest.SeedEquipment(g, me.ID, "Sword of Fire and Ice", t8346FireAndIceOracle), knight)
	effectstest.DeclareAttack(t, g, opp.ID, knight)
	myHand, oppLife := len(me.Hand.Cards), opp.Life
	if ch := t8346Settle(t, g, game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID}); ch != nil {
		t.Fatalf("%s beside Sword of Fire and Ice asked: %q", name, ch.TriggerOrderWhy)
	}
	if got := t180Charge(g, jitte); got != charge {
		t.Errorf("%s has %d charge counters, want %d", name, got, charge)
	}
	if opp.Life != oppLife-6 {
		t.Errorf("life %d → %d, want 6 (the Knight's 4 and the Sword's 2)", oppLife, opp.Life)
	}
	if got := len(me.Hand.Cards); got != myHand+1 {
		t.Errorf("my hand %d → %d, want the Sword's draw", myHand, got)
	}
}

// The counter-case: on Thrummingbird the Jitte's counter and the bird's
// proliferate do show their order (proliferating after the counter gives
// the Jitte a second one), so the batch still asks.
func TestLostJitteBesideProliferateStillAsks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	me.TriggerOrder = game.TriggerOrderWhenItMatters
	bird := effectstest.PushCatalogPermanent(g, me.ID, "Thrummingbird", "Creature — Bird Horror", effectstest.OracleByName("Thrummingbird"), false)
	effectstest.NcdAttach(t, g, effectstest.SeedEquipment(g, me.ID, "Lost Jitte", t180LostJitteOracle), bird)
	effectstest.DeclareAttack(t, g, opp.ID, bird)
	if ch := t8346Settle(t, g, game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID}); ch == nil {
		t.Fatal("Lost Jitte beside Thrummingbird's proliferate didn't ask")
	}
}
