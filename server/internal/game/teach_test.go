package game

import (
	"testing"

	"github.com/google/uuid"
)

// teach_test.go — teach (teach.go, S82 GAP8b, #6479); Pyromancy 101
// plays it in the effects tests.

// A taught card grants the creature it is taught to the teach bundle; a
// cipher card encoded the same way grants cipher's. Only the teach cost
// on the catalog definition tells them apart.
func TestTaughtCardGrantsTheTeachBundleNotCiphers(t *testing.T) {
	const teachKey, cipherKey = "test-teach-lesson", "test-cipher-sorcery"
	prev := CatalogLookup
	CatalogLookup = func(k string) *CardDef {
		switch k {
		case teachKey:
			return &CardDef{TeachCost: "{1}{R}"}
		case cipherKey:
			return &CardDef{}
		}
		if prev != nil {
			return prev(k)
		}
		return nil
	}
	t.Cleanup(func() { CatalogLookup = prev })

	if got := TeachCostOf(Card{OracleID: teachKey}); got != "{1}{R}" {
		t.Errorf("TeachCostOf = %q, want {1}{R}", got)
	}
	if got := TeachCostOf(Card{OracleID: cipherKey}); got != "" {
		t.Errorf("a card with no teach has teach cost %q", got)
	}

	g := newActiveGame(t)
	me := g.Seats[0]
	host := uuid.New()
	g.Battlefield.PushTop(Card{InstanceID: host, Name: "Host", TypeLine: "Creature — Bear", Owner: me.ID, Controller: me.ID})
	taught, encoded := uuid.New(), uuid.New()
	ref := PermissionCardRef{ID: host}
	g.Exile.PushTop(Card{InstanceID: taught, Name: "Lesson", OracleID: teachKey, Owner: me.ID, EncodedOn: ref, EncodedAt: 1})
	g.Exile.PushTop(Card{InstanceID: encoded, Name: "Cipher", OracleID: cipherKey, Owner: me.ID, EncodedOn: ref, EncodedAt: 2})

	var keys map[uuid.UUID]string
	g.WithWriteLock(func() {
		keys = map[uuid.UUID]string{}
		for _, e := range g.cipherContinuousEffectsLocked() {
			ge := e.(cipherGrantEffect)
			keys[ge.card] = ge.key
		}
	})
	if keys[taught] != TeachGrantKey {
		t.Errorf("the taught card grants %q, want %q", keys[taught], TeachGrantKey)
	}
	if keys[encoded] != CipherGrantKey {
		t.Errorf("the encoded cipher card grants %q, want %q", keys[encoded], CipherGrantKey)
	}
}
