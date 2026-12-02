package game

import (
	"testing"

	"github.com/google/uuid"
)

// attacks_unblocked_event_test.go — S82 (#5592): a completed block
// declaration emits one EventAttacksUnblocked per creature it left
// unblocked (CR 509.3g), after its EventBlockersDeclared, and none for a
// blocked attacker.
// watchAttacksUnblocked puts a permanent with a trigger watching
// EventAttacksUnblocked on seat 0's battlefield.
func watchAttacksUnblocked(t *testing.T, g *Game) {
	t.Helper()
	const oracle = "test-attacks-unblocked-watcher"
	withCatalogTriggers(t, func(key string) []TriggeredAbility {
		if key != oracle {
			return nil
		}
		return []TriggeredAbility{{Watches: []EventKind{EventAttacksUnblocked}, Key: "test watcher",
			AppliesTo: func(Event, *Card, Characteristic, *Game) bool { return false }}}
	})
	g.Battlefield.PushTop(Card{InstanceID: uuid.New(), Name: "Watcher", OracleID: oracle, TypeLine: "Enchantment",
		Owner: g.Seats[0].ID, Controller: g.Seats[0].ID})
}

func TestCompletedDeclarationNamesEachUnblockedAttacker(t *testing.T) {
	g := newActiveGame(t)
	watchAttacksUnblocked(t, g)
	bear := pushCombatant(t, g, g.Seats[0], "Bear", 2, 2)
	ogre := pushCombatant(t, g, g.Seats[0], "Ogre", 3, 3)
	elf := pushCombatant(t, g, g.Seats[0], "Elf", 1, 1)
	wall := pushCombatant(t, g, g.Seats[1], "Wall", 0, 4)
	declareAttacks(t, g, bear, ogre, elf)
	def := g.Seats[1].ID
	if err := g.DeclareBlocker(wall, ogre); err != nil {
		t.Fatalf("DeclareBlocker: %v", err)
	}
	if err := g.FinishBlocks(def); err != nil {
		t.Fatalf("FinishBlocks: %v", err)
	}
	var declaredSeq uint64
	named := map[string]uint64{}
	for _, ev := range g.Events {
		switch ev.Kind {
		case EventBlockersDeclared:
			declaredSeq = ev.Seq
		case EventAttacksUnblocked:
			if ev.Actor != def || ev.CardID != ev.Source || ev.CardID != ev.Target {
				t.Errorf("malformed event %+v", ev)
			}
			named[ev.CardID.String()] = ev.Seq
		}
	}
	if len(named) != 2 {
		t.Fatalf("%d attackers named unblocked, want 2 (the Bear and the Elf): %v", len(named), named)
	}
	for _, id := range []string{bear.String(), elf.String()} {
		seq, ok := named[id]
		if !ok {
			t.Errorf("unblocked attacker %s not named", id)
		}
		if seq <= declaredSeq {
			t.Errorf("unblocked event %d does not follow the declaration %d", seq, declaredSeq)
		}
	}
	if _, ok := named[ogre.String()]; ok {
		t.Error("a blocked attacker was named unblocked")
	}
}

// With nothing watching the kind, a declaration emits none: a table with no
// such ability keeps the event log it had (as EventTriggerPlaced does).
func TestUnwatchedDeclarationEmitsNoUnblockedEvents(t *testing.T) {
	g := newActiveGame(t)
	bear := pushCombatant(t, g, g.Seats[0], "Bear", 2, 2)
	declareAttacks(t, g, bear)
	if err := g.FinishBlocks(g.Seats[1].ID); err != nil {
		t.Fatalf("FinishBlocks: %v", err)
	}
	for _, ev := range g.Events {
		if ev.Kind == EventAttacksUnblocked {
			t.Fatalf("an unwatched declaration emitted %+v", ev)
		}
	}
}
