package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_nelly_borca_8577_test.go — #8577: Nelly Borca,
// Impulsive Accuser's "you and the controller of those creatures each
// draw a card" was a closure, so it asked beside Puppet Master, String
// Puller's Treasure whenever a goaded creature hit another opponent (11
// prompts in the trig84 audit). The row is an effects.Do of two declared
// draws now: its controller's, and the damaging creatures' controller's
// (TheDamagerControllerDraws, read off the triggering event).

const (
	nellyBorcaOracle   = "7ef5b2b6-86da-4e4a-9456-dcbb878936c4"
	puppetMasterOracle = "376c6257-4a1a-42d4-8931-72068f38727f"
)

func TestNellyBorcasDrawRowDeclaresBothDraws(t *testing.T) {
	for _, r := range game.CatalogTriggers(nellyBorcaOracle) {
		if r.Key != "Nelly Borca — you and the controller of those creatures each draw a card" {
			continue
		}
		fp := r.Footprint
		if len(fp) != 2 || fp[0].Kind != game.FootprintDraw || fp[0].N != 1 ||
			fp[1].Kind != game.FootprintDamagerControllerDraws || fp[1].N != 1 {
			t.Fatalf("footprint %+v, want your draw and the damager's", fp)
		}
		return
	}
	t.Fatal("no draw row on Nelly Borca")
}

// nellyBoard: Nelly and Puppet Master on my side, and a creature the
// second seat controls, goaded by me, that has just dealt combat damage
// to the third seat. Extra is put on my side too.
func nellyBoard(t *testing.T, extra ...func(g *game.Game, me *game.Player)) (g *game.Game, me, dealer *game.Player) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me, dealer, victim := g.Seats[0], g.Seats[1], g.Seats[2]
	effectstest.PushCatalogPermanent(g, me.ID, "Nelly Borca, Impulsive Accuser", "Legendary Creature — Human Detective", nellyBorcaOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Puppet Master, String Puller", "Legendary Creature — Human Wizard", puppetMasterOracle, false)
	for _, f := range extra {
		f(g, me)
	}
	effectstest.ToMain(t, g)
	bear := effectstest.PushVanillaCreature(g, dealer.ID, "Bear B", 2, 2)
	g.WithWriteLock(func() {
		g.GoadForEffect(bear, me.ID)
		g.EmitEvent(game.Event{Kind: game.EventDealDamage, Source: bear, Target: victim.ID, Actor: dealer.ID, Amount: 2, Combat: true})
	})
	return g, me, dealer
}

// The audit's batch: Nelly's two draws and Puppet Master's Treasure
// can't change each other, so no prompt, and all three happen.
func TestNellyBorcasDrawBesidePuppetMastersTreasureDoesNotAsk(t *testing.T) {
	g, me, dealer := nellyBoard(t)
	mine, theirs := handSize(g, me), handSize(g, dealer)
	treasures := len(effectstest.BattlefieldIDsNamed(g, "Treasure"))
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if handSize(g, me) != mine+1 || handSize(g, dealer) != theirs+1 {
		t.Errorf("hands %d → %d and %d → %d, want one card each", mine, handSize(g, me), theirs, handSize(g, dealer))
	}
	if n := len(effectstest.BattlefieldIDsNamed(g, "Treasure")) - treasures; n != 1 {
		t.Errorf("%d Treasures made, want 1", n)
	}
}

// Smothering Tithe reacts to the dealer's draw with a payment the check
// can't compare, so the same batch still asks.
func TestNellyBorcasDrawBesidePuppetMasterUnderSmotheringTitheStillAsks(t *testing.T) {
	g, _, _ := nellyBoard(t, func(g *game.Game, me *game.Player) {
		o := effectstest.OracleByName("Smothering Tithe")
		if o == "" {
			t.Fatal("no catalog row for Smothering Tithe")
		}
		effectstest.PushCatalogPermanent(g, me.ID, "Smothering Tithe", "Enchantment", o, false)
	})
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
		t.Error("Nelly's draws beside Puppet Master's Treasure under Smothering Tithe did not ask")
	}
}

// #9789: the attack trigger's pick declares a goad and a suspicion and
// nothing else, so no reader counts the trigger as removal at it.
func TestNellyBorcasAccuseDeclaresAGoad(t *testing.T) {
	for _, r := range game.CatalogTriggers(nellyBorcaOracle) {
		if r.Key != "Nelly Borca — suspect target creature, then goad all suspected creatures" {
			continue
		}
		if r.Purpose.Targets == nil {
			t.Fatal("the attack row declares no targets")
		}
		tg := *r.Purpose.Targets
		if len(tg) != 1 || tg[0].Slot != 0 || !tg[0].Goads || tg[0].IsZero() {
			t.Fatalf("targets %+v, want one goad entry on slot 0", tg)
		}
		return
	}
	t.Fatal("no attack row on Nelly Borca")
}
