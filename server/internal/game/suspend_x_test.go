package game

import (
	"errors"
	"testing"
)

// suspend_x_test.go — #5537: "Suspend X—{X}{3}{U}. X can't be 0." (Aeon
// Chronicler). The X is chosen as the special action is taken (CR 107.3d),
// paid in the {X}, and is the number of time counters; X = 0 is refused.

const suspendXCost = "{X}{1}{U}"

func withSuspendXCard(t *testing.T) {
	t.Helper()
	withCatalogSpecialActions(t, func(id string) []SpecialAction {
		if id != suspendOracle {
			return nil
		}
		return []SpecialAction{{
			Kind: SpecialActionSuspend, Cost: suspendXCost, CountersFromX: true, Label: SuspendXLabel(suspendXCost),
		}}
	})
	withZoneTriggerCard(t, suspendOracle, []TriggeredAbility{SuspendUpkeepTrigger(), SuspendLastCounterTrigger()})
}

func suspendXGame(t *testing.T, blue int) (*Game, *Player) {
	t.Helper()
	g := newActiveGame(t)
	me := g.Seats[0]
	withSuspendXCard(t)
	advanceTo(t, g, StepPrecombatMain)
	for range blue {
		me.ManaPool.AddMana(ManaToken{Color: "U"})
	}
	return g, me
}

func TestSuspendXExilesWithTheChosenNumberOfTimeCounters(t *testing.T) {
	g, me := suspendXGame(t, 5)
	card := seedHandCard(me, "Chronicle", suspendOracle, "Creature — Avatar", "{3}{U}{U}")
	if err := g.PerformSpecialAction(me.ID, card.InstanceID, SpecialActionSuspend, SpecialActionParams{Strict: true, XValue: 3}); err != nil {
		t.Fatalf("suspend for X=3: %v", err)
	}
	if got := me.ManaPool.Total(); got != 0 {
		t.Errorf("%d mana left, want 0: X=3 costs {3}{1}{U}", got)
	}
	if n := timeCounters(g, card.InstanceID); n != 3 {
		t.Errorf("time counters = %d, want the chosen 3", n)
	}
	var label string
	for _, ev := range g.Events {
		if ev.Kind == EventSpecialAction && ev.CardID == card.InstanceID {
			label = ev.Label
		}
	}
	if label != "Suspend X—{X}{1}{U} for X=3" {
		t.Errorf("log label = %q, want the cost and the X paid", label)
	}
}

func TestSuspendXRefusesXZeroAndAnXItCannotPay(t *testing.T) {
	g, me := suspendXGame(t, 5)
	card := seedHandCard(me, "Chronicle", suspendOracle, "Creature — Avatar", "{3}{U}{U}")
	if err := g.PerformSpecialAction(me.ID, card.InstanceID, SpecialActionSuspend, SpecialActionParams{Strict: true}); !errors.Is(err, ErrInvalidParam) {
		t.Errorf("suspend for X=0 = %v, want ErrInvalidParam (X can't be 0)", err)
	}
	if err := g.PerformSpecialAction(me.ID, card.InstanceID, SpecialActionSuspend, SpecialActionParams{Strict: true, XValue: 4}); !errors.Is(err, ErrInsufficientMana) {
		t.Errorf("suspend for X=4 with five mana = %v, want ErrInsufficientMana", err)
	}
	if handCard(me, card.InstanceID) == nil {
		t.Fatal("a refused suspend moved the card")
	}
	if got := me.ManaPool.Total(); got != 5 {
		t.Errorf("%d mana left after refusals, want 5", got)
	}
}

func TestSuspendWithAFixedNRefusesAnX(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	withSuspendCard(t, 3, "{R}")
	advanceTo(t, g, StepPrecombatMain)
	me.ManaPool.AddMana(ManaToken{Color: "R"})
	me.ManaPool.AddMana(ManaToken{Color: "R"})
	card := seedHandCard(me, "Rift Bolt", suspendOracle, "Sorcery", "{2}{R}")
	if err := g.PerformSpecialAction(me.ID, card.InstanceID, SpecialActionSuspend, SpecialActionParams{Strict: true, XValue: 1}); !errors.Is(err, ErrInvalidParam) {
		t.Errorf("X on a Suspend 3—{R} = %v, want ErrInvalidParam", err)
	}
}

func TestSuspendXCeilingAndFloor(t *testing.T) {
	g, me := suspendXGame(t, 3)
	card := seedHandCard(me, "Chronicle", suspendOracle, "Creature — Avatar", "{3}{U}{U}")
	sa := SpecialActionOffered(card, SpecialActionSuspend)
	if sa == nil || !SpecialActionDemandsX(*sa) || SpecialActionXFloor(*sa) != 1 {
		t.Fatalf("offer %+v: want one that demands an X of at least 1", sa)
	}
	var x int
	var ok bool
	g.ReadSnapshot(func() { x, ok = g.SpecialActionXCeilingForEffect(me.ID, card, *sa) })
	if !ok || x != 1 {
		t.Errorf("ceiling = %d (%v), want 1 from three mana", x, ok)
	}
	me.ManaPool = nil
	me.ManaPool.AddMana(ManaToken{Color: "U"})
	me.ManaPool.AddMana(ManaToken{Color: "U"})
	g.ReadSnapshot(func() { x, ok = g.SpecialActionXCeilingForEffect(me.ID, card, *sa) })
	if ok {
		t.Errorf("ceiling = %d with two mana, want none: X=0 is not an answer", x)
	}
}
