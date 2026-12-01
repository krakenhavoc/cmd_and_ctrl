package testsg

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const guardianAngelOracle = "1a91ca69-e890-41dc-866b-3aabf10c9a9c"

// castGuardianAngel casts Guardian Angel for X on `target` from the active
// seat, with X+1 Plains to pay for it, and resolves it.
func castGuardianAngel(t *testing.T, g *game.Game, x int, target []game.TargetRef) *game.Player {
	t.Helper()
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	for i := 0; i < x+1; i++ {
		effectstest.SeedManaLand(g, me.ID, "Plains", "Basic Land — Plains", "W")
	}
	id := effectstest.B13HandCard(me, "Guardian Angel", "Instant", guardianAngelOracle)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Targets: target, XValue: x, Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("cast Guardian Angel: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	return me
}

func payGuardianAngel(g *game.Game, me *game.Player, target uuid.UUID) error {
	return g.PerformSpecialAction(me.ID, target, game.SpecialActionPayToPrevent, game.SpecialActionParams{Strict: true, AutoTap: true})
}

// The X shield, then each {1} paid adds 1 more to the same creature.
func TestGuardianAngelShieldsXAndOneMorePerPayment(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.PushBear(g, me.ID, "Shielded Bear", 10)
	castGuardianAngel(t, g, 2, effectstest.CardTarget(bear))
	effectstest.SeedManaLand(g, me.ID, "Mountain", "Basic Land — Mountain", "R")
	effectstest.SeedManaLand(g, me.ID, "Mountain", "Basic Land — Mountain", "R")
	for i := 0; i < 2; i++ {
		if err := payGuardianAngel(g, me, bear); err != nil {
			t.Fatalf("payment %d: %v", i+1, err)
		}
	}
	if g.Stack.Size() != 0 {
		t.Errorf("a payment used the stack")
	}
	g.WithWriteLock(func() {
		_ = g.DealDamageToCreatureForEffect(uuid.New(), bear, 5)
	})
	if len(g.PendingChoices) != 0 {
		t.Fatalf("%d prompts: one spell's shields on one creature ask nothing", len(g.PendingChoices))
	}
	if got := effectstest.DamageMarkedOn(g, bear); got != 1 {
		t.Errorf("marked = %d, want 1 (X=2 plus two payments prevented 4 of 5)", got)
	}
}

// A player target: the payments shield that player.
func TestGuardianAngelShieldsAPlayer(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	castGuardianAngel(t, g, 0, []game.TargetRef{{Kind: game.TargetPlayer, ID: me.ID}})
	effectstest.SeedManaLand(g, me.ID, "Mountain", "Basic Land — Mountain", "R")
	if err := payGuardianAngel(g, me, me.ID); err != nil {
		t.Fatalf("pay: %v", err)
	}
	life := me.Life
	g.WithWriteLock(func() {
		_ = g.DealDamageToPlayerForEffect(uuid.New(), me.ID, 3)
	})
	if me.Life != life-2 {
		t.Errorf("life %d, want %d (1 of 3 prevented)", me.Life, life-2)
	}
}

// The refusals: no mana, another player, another recipient, a creature
// that has left (CR 400.7), and after the turn ends.
func TestGuardianAngelPaymentRefusals(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	bear := effectstest.PushBear(g, me.ID, "Shielded Bear", 10)
	other := effectstest.PushBear(g, me.ID, "Other Bear", 10)
	castGuardianAngel(t, g, 0, effectstest.CardTarget(bear))
	effectstest.SeedManaLand(g, me.ID, "Mountain", "Basic Land — Mountain", "R")
	if err := payGuardianAngel(g, opp, bear); !errors.Is(err, game.ErrSpecialActionNotOffered) {
		t.Error("another player paid the spell's controller's grant")
	}
	if err := payGuardianAngel(g, me, other); !errors.Is(err, game.ErrSpecialActionNotOffered) {
		t.Errorf("a payment on another creature = %v, want ErrSpecialActionNotOffered", err)
	}
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, bear); err != nil {
		t.Fatalf("bounce: %v", err)
	}
	if err := payGuardianAngel(g, me, bear); !errors.Is(err, game.ErrSpecialActionNotOffered) {
		t.Errorf("a payment on a creature that left = %v, want ErrSpecialActionNotOffered", err)
	}
}

// "Until end of turn": the grant does not reach the next turn.
func TestGuardianAngelGrantEndsWithTheTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	castGuardianAngel(t, g, 0, []game.TargetRef{{Kind: game.TargetPlayer, ID: me.ID}})
	var offers int
	g.WithWriteLock(func() { offers = len(g.PayToPreventOffersLocked(me.ID)) })
	if offers != 1 {
		t.Fatalf("%d offers after resolving, want 1", offers)
	}
	effectstest.AdvanceToNextSeatsTurn(t, g)
	g.WithWriteLock(func() { offers = len(g.PayToPreventOffersLocked(me.ID)) })
	if offers != 0 {
		t.Errorf("%d offers on the next turn, want 0", offers)
	}
}
