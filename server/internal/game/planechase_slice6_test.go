package game

import (
	"testing"

	"github.com/google/uuid"
)

// planechase_slice6_test.go — ADR 0216 slice 6 (S82 GAP8 seam S8-07,
// #6479): triggered mana abilities of a face-up plane, the "until a player
// planeswalks" duration and phase-out, and chaos ensuing for one named
// planar card (CR 311.7's last case).

// planeswalkNow makes `p` planeswalk (CR 701.31): away from every face-up
// card, to the top of the planar deck.
func planeswalkNow(t *testing.T, g *Game, p *Player) {
	t.Helper()
	g.WithWriteLock(func() {
		if err := g.PlaneswalkForEffect(p.ID); err != nil {
			t.Fatalf("PlaneswalkForEffect: %v", err)
		}
	})
}

// CR 901.11: an effect that lasts "until a player planeswalks" ends as the
// next player planeswalks, whoever it is; until then it holds.
func TestUntilAPlayerPlaneswalksEndsAtTheNextPlaneswalk(t *testing.T) {
	g, p := planechaseMain(t)
	other := g.Seats[1-g.Turn.ActiveSeat]
	g.WithWriteLock(func() {
		g.GrantCastBanForEffect(other.ID, CastBanRule{Kind: CastBanOutright}, "test — can't cast spells", uuid.Nil, UntilAPlayerPlaneswalksDuration())
	})
	if len(other.Statics) != 1 {
		t.Fatalf("statics = %d, want the cast ban", len(other.Statics))
	}
	// A turn boundary does not end it.
	g.WithWriteLock(func() { g.ClearEndOfTurnScopedStaticsLocked() })
	if len(other.Statics) != 1 {
		t.Fatal("the end of a turn ended an until-a-player-planeswalks effect")
	}
	planeswalkNow(t, g, p)
	if len(other.Statics) != 0 {
		t.Errorf("statics after the planeswalk = %+v, want none", other.Statics)
	}
}

// A planeswalk that leaves every face-up plane where it is (Norn's
// Seedcore's) is still a planeswalk (CR 901.11): the effect ends.
func TestUntilAPlayerPlaneswalksEndsWithoutAPlaneswalkAway(t *testing.T) {
	g, p := planechaseMain(t)
	g.WithWriteLock(func() {
		g.GrantCastBanForEffect(p.ID, CastBanRule{Kind: CastBanOutright}, "test — can't cast spells", uuid.Nil, UntilAPlayerPlaneswalksDuration())
		if err := g.PlaneswalkToRevealedPlaneForEffect(p.ID); err != nil {
			t.Fatalf("PlaneswalkToRevealedPlaneForEffect: %v", err)
		}
	})
	if len(g.PlanarFaceUpCards()) != 2 {
		t.Fatalf("face up = %d, want both planes", len(g.PlanarFaceUpCards()))
	}
	if len(p.Statics) != 0 {
		t.Errorf("statics = %+v, want the ban ended", p.Statics)
	}
}

// The duration kind survives a restore point, and a binary refuses it
// with a stamp it can never carry.
func TestUntilAPlayerPlaneswalksIsAKnownDurationKind(t *testing.T) {
	d := UntilAPlayerPlaneswalksDuration()
	// Appended after UntilTurnedFaceDown: its persisted int is 18, and it
	// is the last kind this binary knows.
	if int(UntilAPlayerPlaneswalks) != 18 || (UntilAPlayerPlaneswalks + 1).Known() {
		t.Errorf("UntilAPlayerPlaneswalks = %d; want 18 and the last known kind", UntilAPlayerPlaneswalks)
	}
	if !d.Kind.Known() || d.Kind.String() != "until a player planeswalks" {
		t.Fatalf("kind %d: known %v, %q", d.Kind, d.Kind.Known(), d.Kind.String())
	}
	if msg := d.Problem(); msg != "" {
		t.Errorf("a fresh duration is invalid: %s", msg)
	}
	d.Ended = true
	if msg := d.Problem(); msg != "" {
		t.Errorf("an ended duration is invalid: %s", msg)
	}
	d.SourceEpoch = 3
	if msg := d.Problem(); msg == "" {
		t.Error("an object epoch on the duration was accepted")
	}
}

// Unyaro's "they phase out until a player planeswalks": off the untap
// step's clock (CR 502.1), in as the next player planeswalks, and the flag
// survives a restore point.
func TestPhaseOutUntilAPlayerPlaneswalks(t *testing.T) {
	g, p := planechaseMain(t)
	bear := pushBattlefieldForTest(g, p.ID, "Grizzly Bears", "Creature — Bear", "")
	g.WithWriteLock(func() { g.PhaseOutUntilAPlayerPlaneswalksForEffect(uuid.Nil, bear) })
	if findCardOnBattlefield(g, bear) >= 0 {
		t.Fatal("the creature did not phase out")
	}
	g.WithWriteLock(func() { g.performPhasingLocked(p.ID) })
	if findCardOnBattlefield(g, bear) >= 0 {
		t.Fatal("the creature phased in at its controller's untap step")
	}
	_, restored := roundTrip(t, g)
	found := false
	for _, c := range restored.PhasedOut.Cards {
		if c.InstanceID == bear {
			found = c.PhaseInOnPlaneswalk
		}
	}
	if !found {
		t.Error("the restore lost the until-a-player-planeswalks phase-out")
	}
	planeswalkNow(t, g, p)
	if findCardOnBattlefield(g, bear) < 0 {
		t.Fatal("the creature did not phase in as a player planeswalked")
	}
	for _, c := range g.Battlefield.Cards {
		if c.InstanceID == bear && c.PhaseInOnPlaneswalk {
			t.Error("the phased-in creature still carries the flag")
		}
	}
}

// CR 901.7 / 605.1b: a face-up plane's triggered mana ability fires for
// every player's tap, and adds the mana to whoever tapped; a plane still
// in the planar deck does nothing.
func TestAFaceUpPlanesManaTriggerFires(t *testing.T) {
	g, p := planechaseMain(t)
	other := g.Seats[1-g.Turn.ActiveSeat]
	plane, deckPlane := g.PlanarFaceUpCards()[0], g.PlanarDeckCards()[0]
	withCatalogManaTriggers(t, func(key string) []ManaTrigger {
		if key != plane.OracleID && key != deckPlane.OracleID {
			return nil
		}
		return []ManaTrigger{{
			Label:     "test plane — add one mana of any type that land produced",
			AppliesTo: func(prod ManaProduced, _ *Card, _ *Game) bool { return prod.Source.IsLand() },
			Produced:  func(prod ManaProduced, _ *Card, _ *Game) string { return prod.ProducedColorPipe() },
		}}
	})
	_ = p
	forest := pushForest(g, other)
	if err := g.ActivateManaAbility(other.ID, forest, 0, ManaAbilityParams{}); err != nil {
		t.Fatalf("ActivateManaAbility: %v", err)
	}
	if got := poolColors(other); got["G"] != 2 {
		t.Errorf("pool = %v, want the Forest's {G} and the plane's", got)
	}
	var exists bool
	g.ReadSnapshot(func() { exists = g.manaTriggersExistLocked() })
	if !exists {
		t.Error("the gate does not see the face-up plane's mana trigger")
	}
}

// CR 311.7's last case: chaos ensuing for one planar card still in the
// planar deck triggers that card's chaos ability alone, under the planar
// controller; the face-up plane's does not trigger.
func TestChaosEnsuesForAPlanarDeckCard(t *testing.T) {
	g, p := planechaseMain(t)
	other := g.Seats[1-g.Turn.ActiveSeat]
	up, deck := g.PlanarFaceUpCards()[0], g.PlanarDeckCards()
	named, unnamed := deck[0], deck[1]
	withCatalogTriggers(t, func(string) []TriggeredAbility {
		return []TriggeredAbility{{
			Watches: []EventKind{EventRollDie, EventChaosEnsues}, Key: "chaos",
			AppliesTo: func(ev Event, src *Card, _ Characteristic, _ *Game) bool {
				if ev.Kind == EventChaosEnsues {
					return ev.CardID == uuid.Nil || ev.CardID == src.InstanceID
				}
				return ev.PlanarFace == PlanarFaceChaos
			},
			Effect: func(*Game, *StackItem) error { return nil },
		}}
	})
	g.WithWriteLock(func() { g.ChaosEnsuesForPlanarCardForEffect(other.ID, uuid.Nil, named.InstanceID) })
	if countSourced(g, named.InstanceID) != 1 {
		t.Fatal("the named planar card's chaos ability did not trigger")
	}
	for _, it := range g.PendingTriggers {
		if it.SourceCardID == named.InstanceID && it.Controller != p.ID {
			t.Errorf("controlled by %v, want the planar controller", it.Controller)
		}
	}
	if countSourced(g, up.InstanceID) != 0 || countSourced(g, unnamed.InstanceID) != 0 {
		t.Error("a card chaos did not ensue for triggered")
	}
	// A card in neither place: nothing is announced.
	n := len(g.Events)
	g.WithWriteLock(func() { g.ChaosEnsuesForPlanarCardForEffect(other.ID, uuid.Nil, uuid.New()) })
	if len(g.Events) != n {
		t.Error("chaos ensued for a card that is not a planar card")
	}
}

// RevealTopPlanarCardsForEffect reveals the top cards to every seat, top
// first, and moves nothing; PutRevealedPlanarCardsOnBottomForEffect asks
// the order while more than one is left.
func TestRevealTopPlanarCardsAndBottomThemInAnyOrder(t *testing.T) {
	g, p := planechaseMain(t)
	before := g.PlanarDeckCards()
	var ids []uuid.UUID
	g.WithWriteLock(func() { ids = g.RevealTopPlanarCardsForEffect(p.ID, 3) })
	if len(ids) != 3 || ids[0] != before[len(before)-1].InstanceID {
		t.Fatalf("revealed %v, want the top three, top first", ids)
	}
	if len(g.PlanarDeckCards()) != len(before) {
		t.Fatal("the reveal moved a card")
	}
	g.WithWriteLock(func() { g.PutRevealedPlanarCardsOnBottomForEffect(p.ID, ids) })
	if len(g.PendingChoices) == 0 {
		t.Fatal("no order was asked for three revealed cards")
	}
}
