package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// planes_s901_serras_jaces_realm_test.go — S82 seam S9-01 (#6479): Serra's
// Jace's Realm's mill-then-return on planeswalk, its self-defined Phantasmal
// Angel on each instant or sorcery you cast (sacrificed when targeted), and
// its chaos untap bounded by 1 plus your Illusions.

var s901Realm = effectstest.PlaneFixture{Oracle: "36be0bcd-c5a7-4869-a999-795f87cb8032", Name: "Serra's Jace's Realm", TypeLine: "Plane — Serra's Jace's Realm"}

func TestS901SerrasJacesRealmIsRegisteredFull(t *testing.T) {
	requirePlaneRegisteredFull(t, s901Realm)
	if effects.SelfDefinedTokens["Phantasmal Angel"] != s901Realm.Oracle {
		t.Error("Phantasmal Angel is not recorded as defined by Serra's Jace's Realm")
	}
}

func TestS901SerrasJacesRealmMillsFourThenEachPlayerReturnsAnInstantOrSorcery(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s901Realm)
	effectstest.AdvanceToMain(t, g)
	me := f196Me(g)
	type before struct{ hand, gy, lib int }
	was := map[uuid.UUID]before{}
	hands := map[uuid.UUID]map[uuid.UUID]bool{}
	g.WithWriteLock(func() {
		for _, p := range g.Seats {
			id := uuid.New()
			p.Graveyard.PushTop(game.Card{InstanceID: id, Name: "Old Spell", TypeLine: "Instant", ManaCost: "{U}", Owner: p.ID, Controller: p.ID})
			hands[p.ID] = map[uuid.UUID]bool{}
			for _, c := range p.Hand.Cards {
				hands[p.ID][c.InstanceID] = true
			}
			was[p.ID] = before{p.Hand.Size(), p.Graveyard.Size(), p.Library.Size()}
		}
	})
	planeswalkToPlane(t, g, s901Realm.Oracle)
	f196Settle(t, g, me.ID, uuid.Nil, true)
	for _, p := range g.Seats {
		b := was[p.ID]
		if p.Library.Size() != b.lib-4 {
			t.Errorf("%s's library is %d, want %d (milled four)", p.Name, p.Library.Size(), b.lib-4)
		}
		if p.Hand.Size() != b.hand+1 {
			t.Errorf("%s's hand is %d, want %d (one card returned)", p.Name, p.Hand.Size(), b.hand+1)
		}
		if p.Graveyard.Size() != b.gy+3 {
			t.Errorf("%s's graveyard is %d, want %d (four milled, one returned)", p.Name, p.Graveyard.Size(), b.gy+3)
		}
		for _, c := range p.Hand.Cards {
			if !hands[p.ID][c.InstanceID] && !c.IsInstant() && !c.IsSorcery() {
				t.Errorf("%s returned %s, not an instant or sorcery card", p.Name, c.Name)
			}
		}
	}
}

func TestS901SerrasJacesRealmMakesPhantasmalAngelsThatDieWhenTargeted(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s901Realm)
	effectstest.AdvanceToMain(t, g)
	me, opp := f196Me(g), f196Opp(g)
	effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle,
		[]game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	f196Settle(t, g, me.ID, uuid.Nil, false)
	angels := s702Tokens(g, me.ID, "Phantasmal Angel")
	if len(angels) != 1 {
		t.Fatalf("%d Phantasmal Angels after one instant, want 1", len(angels))
	}
	a := angels[0]
	if p, tough := effectstest.PtOf(t, g, a.InstanceID); p != 4 || tough != 4 || !effectstest.HasEffectiveKeyword(t, g, a.InstanceID, "flying") ||
		!a.HasColor("U") || len(a.Colors) != 1 || !a.HasSubtype("Angel") || !a.HasSubtype("Illusion") {
		t.Errorf("the Phantasmal Angel is %d/%d %+v", p, tough, a)
	}

	// A creature spell makes none.
	effectstest.CastCatalogSpell(t, g, "Grizzly Bears", "Creature — Bear", "", nil)
	f196Settle(t, g, me.ID, uuid.Nil, false)
	if n := len(s702Tokens(g, me.ID, "Phantasmal Angel")); n != 1 {
		t.Errorf("%d Phantasmal Angels after a creature spell, want 1", n)
	}

	// Targeted: sacrificed before the Bolt resolves.
	effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle,
		[]game.TargetRef{{Kind: game.TargetCard, ID: a.InstanceID}})
	f196Settle(t, g, me.ID, uuid.Nil, false)
	if effects.OnBattlefield(g, a.InstanceID) {
		t.Error("the targeted Phantasmal Angel is still on the battlefield")
	}
	if n := len(s702Tokens(g, me.ID, "Phantasmal Angel")); n != 1 {
		t.Errorf("%d Phantasmal Angels after the second instant, want 1 (the new one)", n)
	}
}

func TestS901SerrasJacesRealmChaosUntapsUpToOnePlusYourIllusions(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, s901Realm)
	effectstest.AdvanceToMain(t, g)
	me := f196Me(g)
	effectstest.B12Creature(g, me.ID, "Mirage", "Creature — Illusion", 1, 1)
	var tapped []uuid.UUID
	for _, name := range []string{"A", "B", "C"} {
		id := effectstest.B12Creature(g, me.ID, name, "Creature — Bear", 2, 2)
		tapped = append(tapped, id)
	}
	g.WithWriteLock(func() {
		for _, id := range tapped {
			effectstest.FindBattlefieldCardForTest(g, id).Tapped = true
		}
	})
	rollChaos(t, g, me.ID)
	var pick *game.PendingChoice
	for i := 0; i < 10 && pick == nil; i++ {
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind == game.PendingChoicePickTarget {
				pick = c
			}
		}
		if pick == nil {
			effectstest.PassPriorityAroundTable(t, g)
		}
	}
	if pick == nil {
		t.Fatal("no target prompt for the chaos ability")
	}
	refs := func(ids ...uuid.UUID) []game.TargetRef {
		var out []game.TargetRef
		for _, id := range ids {
			out = append(out, game.TargetRef{Kind: game.TargetCard, ID: id})
		}
		return out
	}
	if err := g.ResolvePickTargets(pick.ID, pick.Chooser, refs(tapped...)); err == nil {
		t.Fatal("three targets were accepted with one Illusion (X is 2)")
	}
	if err := g.ResolvePickTargets(pick.ID, pick.Chooser, refs(tapped[0], tapped[1])); err != nil {
		t.Fatalf("two targets: %v", err)
	}
	f196Settle(t, g, me.ID, uuid.Nil, false)
	for i, id := range tapped {
		c, _ := effectstest.LookupBattlefield(g, id)
		if want := i == 2; c.Tapped != want {
			t.Errorf("%s tapped = %v, want %v", c.Name, c.Tapped, want)
		}
	}
}
