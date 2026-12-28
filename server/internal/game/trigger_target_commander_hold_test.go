package game

import (
	"testing"

	"github.com/google/uuid"
)

// trigger_target_commander_hold_test.go — #8096. A targeted "dies"
// trigger's open pick_target prompt must not keep offering a permanent
// that has since left the battlefield, even while the state-based
// actions are held behind a CR 903.9a commander_return question.
//
// The table that found it (precon LCC, seed 780010): one combat damage
// batch killed several creatures, the commander among them, and five
// Sanguinary Priest triggers ("deals 1 damage to any target") were
// queued with Oathsworn Vampire on offer. The next pass took the
// Vampire and asked the commander's owner CR 903.9a, and that pass
// returned at the commander_return hold without re-reading the open
// prompts. The bot answered "any target targeting Oathsworn Vampire",
// the dispatcher refused it with ErrIllegalTarget, and the table
// stalled.
//
// The test's later departure is an Aura falling off its dead host
// (CR 704.5m), which the state-based actions perform one pass after
// the host's death, the same pass that asks CR 903.9a.

const (
	tt8096PriestOracle = "test-8096-priest"
	tt8096AuraOracle   = "test-8096-aura"
)

func tt8096Creature(g *Game, controller uuid.UUID, name, oracle string) uuid.UUID {
	id := uuid.New()
	g.Battlefield.PushTop(Card{
		InstanceID: id,
		Name:       name,
		TypeLine:   "Creature — Test",
		OracleID:   oracle,
		Power:      2,
		Toughness:  2,
		Owner:      controller,
		Controller: controller,
	})
	return id
}

func TestPickTargetDropsACandidateThatLeftWhileACommanderReturnIsAsked(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	priest := tt8096Creature(g, me.ID, "Test Priest", tt8096PriestOracle)
	host := tt8096Creature(g, me.ID, "Test Bear", "")
	commander := commanderOnBattlefield(g, me.ID, me.ID)
	aura := uuid.New()
	g.Battlefield.PushTop(Card{
		InstanceID: aura,
		Name:       "Test Aura",
		TypeLine:   "Enchantment — Aura",
		OracleID:   tt8096AuraOracle,
		Owner:      me.ID,
		Controller: me.ID,
		AttachedTo: TargetRef{Kind: TargetCard, ID: host},
	})
	withCatalogTargetSpec(t, func(id string) *TargetSpec {
		if id == tt8096AuraOracle {
			return enchantCreatureSpec()
		}
		return nil
	})
	withCatalogTriggers(t, func(id string) []TriggeredAbility {
		if id != tt8096PriestOracle {
			return nil
		}
		return []TriggeredAbility{{
			Watches: []EventKind{EventLTB},
			AppliesTo: func(ev Event, source *Card, _ Characteristic, _ *Game) bool {
				return ev.CardID != source.InstanceID && ev.NewZone == ZoneGraveyard &&
					(ev.CardID == host || ev.CardID == commander)
			},
			Targets: &TargetSpec{
				Mode: "permanent", Label: "target permanent", Zones: []ZoneKind{ZoneBattlefield},
				CardOK: func(_ *Game, _ uuid.UUID, _ Card, _ ZoneKind) bool { return true },
				Min:    1, Max: 1,
			},
			Build: func(_ Event, source *Card, _ Characteristic, _ *Game) *StackItem {
				return newTriggeredItemForTest(source, "1 damage to target permanent",
					func(*Game, *StackItem) error { return nil })
			},
		}}
	})

	// One sweep kills the host and the commander. The Priest's two
	// triggers ask with the Aura still on the battlefield, and the next
	// pass puts the Aura in the graveyard and asks CR 903.9a.
	g.WithWriteLock(func() {
		findBattlefieldCard(g, host).DamageMarked = 2
		findBattlefieldCard(g, commander).DamageMarked = 2
	})
	runChecks(g)
	if g.Battlefield.Contains(aura) {
		t.Fatal("the Aura's host died, so CR 704.5m should have put it in the graveyard")
	}
	if len(commanderReturnPrompts(g)) != 1 {
		t.Fatalf("the commander's death should ask CR 903.9a, got %d prompts", len(commanderReturnPrompts(g)))
	}
	asked := 0
	for _, c := range g.PendingChoices {
		if c == nil || c.Kind != PendingChoicePickTarget {
			continue
		}
		asked++
		if hasTargetID(c.PickTargetCards, aura) {
			t.Errorf("the Aura left the battlefield and is still offered: %v", c.PickTargetCards)
		}
		if !hasTargetID(c.PickTargetCards, priest) {
			t.Errorf("the Priest is still on the battlefield and should be offered: %v", c.PickTargetCards)
		}
	}
	if asked != 2 {
		t.Fatalf("pick_target prompts = %d, want the Priest's two", asked)
	}
	// #9496: the prompts wait for CR 903.9a's answer. Then what the prompt
	// offers is what the dispatcher takes.
	answerReturn(t, g, commander, me.ID, true)
	p := findPickTarget(g, me.ID)
	if hasTargetID(p.PickTargetCards, aura) {
		t.Errorf("the Aura is offered once the question is answered: %v", p.PickTargetCards)
	}
	if err := g.ResolvePickTarget(p.ID, me.ID, TargetRef{Kind: TargetCard, ID: p.PickTargetCards[0]}); err != nil {
		t.Fatalf("offered target %s was refused: %v", p.PickTargetCards[0], err)
	}
}
