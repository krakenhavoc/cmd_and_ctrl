package game

import (
	"slices"
	"testing"
)

// face_up_becomes_test.go — S82 GAP11 seam S11-10 (#6479): a secret pinned
// to one face-down permanent changes nothing until it is turned face up,
// then it becomes what the secret says.

func TestASecretBecomesAppliesOnlyAsTheCreatureIsTurnedFaceUp(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	id := pushBattlefieldForTest(g, me.ID, "Hidden Bear", "Creature — Bear", "hidden-bear")
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == id {
				g.Battlefield.Cards[i].Power, g.Battlefield.Cards[i].Toughness = 2, 2
				g.Battlefield.Cards[i].SetFaceDown(FaceDownManifested)
			}
		}
		if !g.SecretlyBecomesAsTurnedFaceUpForEffect(id, FaceUpBecomes{Power: 5, Toughness: 5, Colors: []string{"B"}, CreatureTypes: []string{"Demon"}, Controller: me.ID, SourceName: "Test"}) {
			t.Fatal("the secret was not pinned")
		}
	})
	c, _ := g.LookupCardForEffect(id)
	eff := c.Effective()
	if eff.Power != 2 || eff.Toughness != 2 || len(eff.Colors) != 0 || len(eff.Subtypes) != 0 {
		t.Fatalf("face down with the secret: %d/%d %v %v, want the plain 2/2", eff.Power, eff.Toughness, eff.Colors, eff.Subtypes)
	}
	g.WithWriteLock(func() {
		if !g.TurnFaceUpForEffect(me.ID, me.ID, id) {
			t.Fatal("not turned face up")
		}
	})
	c, _ = g.LookupCardForEffect(id)
	eff = c.Effective()
	if c.FaceDown || eff.Power != 5 || eff.Toughness != 5 || !slices.Equal(eff.Colors, []string{"B"}) || !slices.Equal(eff.Subtypes, []string{"Demon"}) {
		t.Errorf("turned up: face down %v, %d/%d %v %v, want a 5/5 black Demon", c.FaceDown, eff.Power, eff.Toughness, eff.Colors, eff.Subtypes)
	}
}

func TestASecretNeedsAFaceDownPermanent(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	id := pushBattlefieldForTest(g, me.ID, "Bear", "Creature — Bear", "bear")
	g.WithWriteLock(func() {
		if g.SecretlyBecomesAsTurnedFaceUpForEffect(id, FaceUpBecomes{Power: 5, Toughness: 5}) {
			t.Error("a face-up permanent took a secret")
		}
	})
}
