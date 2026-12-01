package game

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

// pay_to_prevent_test.go — S82 (#5458), Guardian Angel: "Until end of
// turn, you may pay {1} any time you could cast an instant. If you do,
// prevent the next 1 damage that would be dealt to that permanent or
// player this turn." A special action (CR 116.1, CR 116.2e's shape) that
// pays {1} and adds a CR 615.7 shield; the payer keeps priority (CR 116.3).

func grantPayToPrevent(t *testing.T, g *Game, payer, target uuid.UUID) {
	t.Helper()
	ok := false
	g.WithWriteLock(func() {
		ok = g.GrantPayToPreventThisTurnForEffect(uuid.Nil, payer, target, 1, "{1}", "test: pay {1} to prevent 1")
	})
	if !ok {
		t.Fatal("the grant was not registered")
	}
}

func payToPrevent(g *Game, payer *Player, target uuid.UUID) error {
	return g.PerformSpecialAction(payer.ID, target, SpecialActionPayToPrevent, SpecialActionParams{Strict: true, AutoTap: true})
}

func payToPreventOffers(g *Game, player uuid.UUID) []PayToPreventOffer {
	var out []PayToPreventOffer
	g.WithWriteLock(func() { out = g.PayToPreventOffersLocked(player) })
	return out
}

// CR 615.7: each payment is a 1-damage shield on the same permanent, and
// the payments stack. CR 116.3: the payer keeps priority.
func TestPayToPreventShieldsThePermanentOncePerPayment(t *testing.T) {
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	me := g.Seats[0]
	bear := pushBear(g, me.ID)
	g.Battlefield.Cards[len(g.Battlefield.Cards)-1].Toughness = 5
	shooter := pushBear(g, g.Seats[1].ID)
	pushBattlefieldForTest(g, me.ID, "Mountain", "Basic Land — Mountain", "")
	pushBattlefieldForTest(g, me.ID, "Mountain", "Basic Land — Mountain", "")
	grantPayToPrevent(t, g, me.ID, bear)
	if offers := payToPreventOffers(g, me.ID); len(offers) != 1 || offers[0].Target != bear || offers[0].Cost != "{1}" || offers[0].Amount != 1 {
		t.Fatalf("offers = %+v, want one {1} payment on the bear", offers)
	}
	for i := 0; i < 2; i++ {
		if err := payToPrevent(g, me, bear); err != nil {
			t.Fatalf("payment %d: %v", i+1, err)
		}
		if g.Seats[g.Turn.PriorityHolder] != me {
			t.Fatalf("after payment %d priority is not with the payer (CR 116.3)", i+1)
		}
	}
	if g.Stack.Size() != 0 {
		t.Errorf("the payment used the stack (%d items)", g.Stack.Size())
	}
	g.WithWriteLock(func() {
		if err := g.DealDamageToCreatureForEffect(shooter, bear, 3); err != nil {
			t.Fatalf("damage: %v", err)
		}
	})
	if len(g.PendingChoices) != 0 {
		t.Fatalf("%d prompts after the damage; one source's shields on one recipient ask no CR 616 order", len(g.PendingChoices))
	}
	if got := damageOn(g, bear); got != 1 {
		t.Errorf("damage marked = %d, want 1 (two payments prevented 2 of 3)", got)
	}
	// The grant lasts the turn: still offered (the mana is spent, so the
	// enumerator would not offer it, but the grant stands).
	if offers := payToPreventOffers(g, me.ID); len(offers) != 1 {
		t.Errorf("after paying, %d offers; the grant may be paid any number of times", len(offers))
	}
}

// A player recipient is shielded the same way.
func TestPayToPreventShieldsAPlayer(t *testing.T) {
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	me, opp := g.Seats[0], g.Seats[1]
	pushBattlefieldForTest(g, me.ID, "Mountain", "Basic Land — Mountain", "")
	grantPayToPrevent(t, g, me.ID, opp.ID)
	if err := payToPrevent(g, me, opp.ID); err != nil {
		t.Fatalf("pay: %v", err)
	}
	before := opp.Life
	g.WithWriteLock(func() {
		if err := g.DealDamageToPlayerForEffect(uuid.Nil, opp.ID, 2); err != nil {
			t.Fatalf("damage: %v", err)
		}
	})
	if opp.Life != before-1 {
		t.Errorf("life = %d, want %d (1 of 2 prevented)", opp.Life, before-1)
	}
}

// The refusals: only the grant's holder, only with mana, only with
// priority, not under split second (no instant can be cast, CR 702.61a),
// and not once the permanent has become a new object (CR 400.7). A refused
// payment changes nothing.
func TestPayToPreventRefusals(t *testing.T) {
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	me, opp := g.Seats[0], g.Seats[1]
	bear := pushBear(g, me.ID)
	grantPayToPrevent(t, g, me.ID, bear)
	pushBattlefieldForTest(g, opp.ID, "Mountain", "Basic Land — Mountain", "")
	if err := payToPrevent(g, opp, bear); !errors.Is(err, ErrSpecialActionNotOffered) {
		t.Errorf("another player's payment = %v, want ErrSpecialActionNotOffered", err)
	}
	if err := payToPrevent(g, me, bear); err == nil {
		t.Error("a payment with no mana was accepted")
	}
	if err := payToPrevent(g, me, opp.ID); !errors.Is(err, ErrSpecialActionNotOffered) {
		t.Errorf("a payment on a recipient with no grant = %v, want ErrSpecialActionNotOffered", err)
	}
	mountain := pushBattlefieldForTest(g, me.ID, "Mountain", "Basic Land — Mountain", "")
	g.WithWriteLock(func() { g.SplitSecondActive = true })
	if err := payToPrevent(g, me, bear); !errors.Is(err, ErrSpecialActionTiming) {
		t.Errorf("under split second = %v, want ErrSpecialActionTiming", err)
	}
	g.WithWriteLock(func() { g.SplitSecondActive = false })
	if tappedOnBattlefield(t, g, mountain) {
		t.Fatal("a refused payment tapped the Mountain")
	}
	if err := g.MoveCardByID(ZoneRef{Kind: ZoneBattlefield}, ZoneRef{Kind: ZoneHand, Owner: me.ID}, bear); err != nil {
		t.Fatalf("bounce: %v", err)
	}
	if offers := payToPreventOffers(g, me.ID); len(offers) != 0 {
		t.Errorf("a permanent that left is still offered: %+v", offers)
	}
	if err := payToPrevent(g, me, bear); !errors.Is(err, ErrSpecialActionNotOffered) {
		t.Errorf("a payment on a permanent that left = %v, want ErrSpecialActionNotOffered", err)
	}
}

// "Until end of turn": the grant is gone after the cleanup step.
func TestPayToPreventEndsAtEndOfTurn(t *testing.T) {
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	me, opp := g.Seats[0], g.Seats[1]
	grantPayToPrevent(t, g, me.ID, opp.ID)
	for range 64 {
		if g.Seats[g.Turn.ActiveSeat] != me {
			break
		}
		finishPendingBlockDeclarations(t, g)
		if err := g.PassPriority(); err != nil {
			t.Fatal(err)
		}
	}
	if offers := payToPreventOffers(g, me.ID); len(offers) != 0 {
		t.Errorf("the grant outlived its turn: %+v", offers)
	}
}

// A table with a live grant is a restore point, and the restored grant
// still pays.
func TestPayToPreventGrantSurvivesARestore(t *testing.T) {
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	me := g.Seats[0]
	bear := pushBear(g, me.ID)
	pushBattlefieldForTest(g, me.ID, "Mountain", "Basic Land — Mountain", "")
	grantPayToPrevent(t, g, me.ID, bear)
	snap := throughJSON(t, g.CaptureSnapshot())
	if !snap.Restorable() {
		t.Fatalf("not a restore point: %+v", snap.Continuations)
	}
	restored, err := snap.RestoreStrict()
	if err != nil {
		t.Fatalf("RestoreStrict: %v", err)
	}
	rme := restored.Seats[0]
	if offers := payToPreventOffers(restored, rme.ID); len(offers) != 1 || offers[0].Target != bear {
		t.Fatalf("restored offers = %+v, want the bear's", offers)
	}
	if err := payToPrevent(restored, rme, bear); err != nil {
		t.Fatalf("restored payment: %v", err)
	}
}

// The grant refuses what it cannot carry.
func TestGrantPayToPreventRefusesMalformed(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	g.WithWriteLock(func() {
		if g.GrantPayToPreventThisTurnForEffect(uuid.Nil, me.ID, uuid.New(), 1, "{1}", "x") {
			t.Error("a grant on nothing was registered")
		}
		if g.GrantPayToPreventThisTurnForEffect(uuid.Nil, me.ID, me.ID, 0, "{1}", "x") {
			t.Error("a grant preventing 0 was registered")
		}
		if g.GrantPayToPreventThisTurnForEffect(uuid.Nil, me.ID, me.ID, 1, "", "x") {
			t.Error("a grant with no cost was registered")
		}
	})
}
