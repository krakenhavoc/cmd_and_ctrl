package game

import (
	"testing"

	"github.com/google/uuid"
)

// ingest_test.go — CR 702.115 as an engine keyword trigger (S82 seam
// S10-14, #6479): one trigger per instance, a printed (imported) and a
// granted ingest both trigger, a creature that loses it does not, and
// only combat damage to a player triggers it. The catalogued ingest cards
// are tested in cards/effects/tests/s82m.

// ingestItems is every ingest trigger waiting on the stack for the
// creature.
func ingestItems(g *Game, creature uuid.UUID) []*StackItem {
	var out []*StackItem
	g.ReadSnapshot(func() {
		for _, it := range g.StackMeta {
			if it != nil && it.SourceCardID == creature && it.Body == ingestExileKey {
				out = append(out, it)
			}
		}
	})
	return out
}

func TestIngestIsCanonicalAndCumulative(t *testing.T) {
	kws, ok := CanonicalKeywords("Ingest")
	if !ok || len(kws) != 1 || kws[0] != KeywordIngest {
		t.Fatalf("CanonicalKeywords(Ingest) = %v, %v", kws, ok)
	}
	if !KeywordIsCumulative(KeywordIngest) {
		t.Error("ingest is not cumulative; CR 702.115b says each instance triggers separately")
	}
	two := Card{Name: "Drone", TypeLine: "Creature — Eldrazi Drone", Keywords: []string{KeywordIngest}}
	eff := two.printedCharacteristic()
	eff.Abilities = AppendKeywordAbility(eff.Abilities, KeywordIngest)
	two.effective = &eff
	if n := IngestCount(&two); n != 2 {
		t.Errorf("printed + granted ingest = %d instances, want 2", n)
	}
	if n := len(TriggersForCard(two)); n != 2 {
		t.Errorf("printed + granted ingest = %d triggers, want 2", n)
	}
	silenced := Card{Name: "Drone", TypeLine: "Creature — Eldrazi Drone", Keywords: []string{KeywordIngest}}
	empty := Characteristic{AbilitiesRemoved: true}
	silenced.effective = &empty
	if n := len(TriggersForCard(silenced)); n != 0 {
		t.Errorf("a creature with no abilities has %d ingest triggers", n)
	}
}

// CR 702.115a end to end: an unblocked ingest creature deals combat
// damage to a player, and that player exiles the top card of their
// library.
func TestIngestExilesTheTopCardOfTheDamagedPlayersLibrary(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	stackLibrary(opp, 3)
	var top uuid.UUID
	var lib int
	g.ReadSnapshot(func() { top, lib = opp.Library.Cards[len(opp.Library.Cards)-1].InstanceID, opp.Library.Size() })
	drone := pushDamageStepCreature(g, me, "Culling Drone", 2, 2, KeywordIngest)
	attackUnblockedIntoDamage(t, g, drone, opp.ID)
	if n := len(ingestItems(g, drone)); n != 1 {
		t.Fatalf("%d ingest triggers on the stack, want 1", n)
	}
	passUntilStackEmpty(t, g)
	g.ReadSnapshot(func() {
		if opp.Library.Size() != lib-1 {
			t.Errorf("library has %d cards, want %d", opp.Library.Size(), lib-1)
		}
		if !g.Exile.Contains(top) {
			t.Error("the top card of the damaged player's library is not in exile")
		}
	})
}

// A granted ingest triggers: a layer-6 grant until end of turn (Oddric,
// Lunar Marquis), and a removal of it in a later timestamp takes the
// trigger with it.
func TestGrantedIngestTriggersAndALostOneDoesNot(t *testing.T) {
	for _, lose := range []bool{false, true} {
		g := newActiveGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		stackLibrary(opp, 3)
		bear := pushDamageStepCreature(g, me, "Bear", 2, 2)
		g.WithWriteLock(func() {
			c := findBattlefieldCard(g, bear)
			g.RegisterScopedEffectForEffect(uuid.Nil, []AffectedObject{PinObject(c.InstanceID, c.EnteredBattlefieldAt)},
				[]Mod{AddKeywordsMod(KeywordIngest)}, g.UntilEndOfTurnDuration(), "gains ingest")
			if lose {
				g.RegisterScopedEffectForEffect(uuid.Nil, []AffectedObject{PinObject(c.InstanceID, c.EnteredBattlefieldAt)},
					[]Mod{RemoveKeywordsMod(KeywordIngest)}, g.UntilEndOfTurnDuration(), "loses ingest")
			}
		})
		attackUnblockedIntoDamage(t, g, bear, opp.ID)
		want := 1
		if lose {
			want = 0
		}
		if n := len(ingestItems(g, bear)); n != want {
			t.Errorf("lose=%v: %d ingest triggers, want %d", lose, n, want)
		}
	}
}

// Noncombat damage to a player is not combat damage.
func TestIngestDoesNotTriggerOnNoncombatDamage(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	drone := pushDamageStepCreature(g, me, "Culling Drone", 2, 2, KeywordIngest)
	g.WithWriteLock(func() {
		g.EmitEvent(Event{Kind: EventDealDamage, Source: drone, Target: opp.ID, Amount: 2})
		g.drainPendingTriggersAPNAPLocked()
	})
	if n := len(ingestItems(g, drone)); n != 0 {
		t.Errorf("noncombat damage put %d ingest triggers on the stack, want 0", n)
	}
}
