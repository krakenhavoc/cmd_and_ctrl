package game

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

// crime_ban_test.go — S82 seam S11-06, "Players can't commit crimes" (Jace's
// Thuuuuunder Junction): CR 700.13's crimes are refused as targets are
// announced (cast, activation, trigger placement, the legal set the picker
// and the bot see), and never re-judged at resolution.

const (
	testCrimeBanPlane = "test-crime-ban-plane"
	testCrimeShock    = "test-crime-shock"
)

// withCrimeBan stubs the catalog so a face-up plane with testCrimeBanPlane
// says "Players can't commit crimes", and testCrimeShock targets any
// creature or player.
func withCrimeBan(t *testing.T) {
	t.Helper()
	withCatalogDefs(t, map[string]*CardDef{testCrimeBanPlane: {PlayersCantCommitCrimes: true}})
	withCatalogTargetSpec(t, func(id string) *TargetSpec {
		if id == testCrimeShock {
			spec := anyCreatureSpec()
			spec.Players = true
			return spec
		}
		return nil
	})
}

// turnUpCrimeBan puts the banning plane face up in the command zone.
func turnUpCrimeBan(g *Game) uuid.UUID {
	plane := NewCard("Crime-Ban Plane", uuid.Nil)
	plane.TypeLine = "Plane — Testworld"
	plane.OracleID = testCrimeBanPlane
	g.WithWriteLock(func() {
		g.PlanarFaceUp = newZone(ZoneCommand, uuid.Nil)
		g.PlanarFaceUp.PushTop(plane)
	})
	return plane.InstanceID
}

func castCrimeShock(g *Game, caster *Player, at TargetRef) error {
	spell := NewCard("Test Shock", caster.ID)
	spell.TypeLine = "Instant"
	spell.OracleID = testCrimeShock
	caster.Hand.PushTop(spell)
	return g.CastSpell(caster.ID, spell.InstanceID, CastSpellParams{Targets: []TargetRef{at}})
}

// A spell can't be cast at an opponent, an opponent's creature or a card in
// an opponent's graveyard while the plane is face up; its own targets stay
// legal, and the ban lifts with the plane.
func TestCrimeBanRefusesACrimeAtTheCast(t *testing.T) {
	withCrimeBan(t)
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	advanceToMain(t, g)
	theirs := pushCombatant(t, g, opp, "Their Bear", 2, 2)
	mine := pushCombatant(t, g, me, "My Bear", 2, 2)
	turnUpCrimeBan(g)

	for _, at := range []TargetRef{{Kind: TargetCard, ID: theirs}, {Kind: TargetPlayer, ID: opp.ID}} {
		if err := castCrimeShock(g, me, at); !errors.Is(err, ErrIllegalTarget) {
			t.Fatalf("a Shock at %v under the ban: got %v, want ErrIllegalTarget", at, err)
		}
	}
	// The legal set the picker and the bot read leaves the crimes out.
	var lt LegalTargets
	g.ReadSnapshot(func() {
		probe := NewCard("Probe", me.ID)
		spec := anyCreatureSpec()
		spec.Players = true
		lt = g.legalTargetsLocked(SourceCast(me.ID, &probe), spec)
	})
	for _, id := range lt.Cards {
		if id == theirs {
			t.Errorf("the legal set offers the opponent's creature")
		}
	}
	for _, id := range lt.Players {
		if id != me.ID {
			t.Errorf("the legal set offers player %v", id)
		}
	}
	if err := castCrimeShock(g, me, TargetRef{Kind: TargetCard, ID: mine}); err != nil {
		t.Fatalf("a Shock at my own Bear: %v", err)
	}
	resolveTop(t, g)

	g.WithWriteLock(func() { g.PlanarFaceUp.Cards = nil })
	if err := castCrimeShock(g, me, TargetRef{Kind: TargetCard, ID: theirs}); err != nil {
		t.Fatalf("a Shock at their Bear once the plane is gone: %v", err)
	}
}

// The ban judges the announcement only: a target that becomes an opponent's
// after it was chosen is still legal as the spell resolves (CR 608.2b), and
// a resolving item's walk is no announcement.
func TestCrimeBanIsNotJudgedAtResolution(t *testing.T) {
	withCrimeBan(t)
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	advanceToMain(t, g)
	mine := pushCombatant(t, g, me, "My Bear", 2, 2)
	turnUpCrimeBan(g)
	if err := castCrimeShock(g, me, TargetRef{Kind: TargetCard, ID: mine}); err != nil {
		t.Fatalf("a Shock at my own Bear: %v", err)
	}
	var item *StackItem
	g.WithWriteLock(func() {
		for _, it := range g.StackMeta {
			item = it
		}
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == mine {
				g.Battlefield.Cards[i].Controller = opp.ID
			}
		}
		g.layerVersion.Add(1)
	})
	ref := TargetRef{Kind: TargetCard, ID: mine}
	g.ReadSnapshot(func() {
		if g.crimeBarredLocked(g.stackItemSourceLocked(item), ref) {
			t.Errorf("the resolution re-check judged a crime")
		}
		if !g.crimeBarredLocked(SourceObject(me.ID, nil).WithTrigger(TriggerContext{}), ref) {
			t.Errorf("a trigger's announcement walk did not judge the crime")
		}
		if !g.crimeBarredLocked(SourceActivating(me.ID, nil), ref) {
			t.Errorf("an activation's announcement walk did not judge the crime")
		}
		if g.crimeBarredLocked(SourceObject(me.ID, nil), ref) {
			t.Errorf("a plain walk (a copy's or a retarget's) judged a crime")
		}
	})
	g.ReadSnapshot(func() {
		if !g.TargetStillLegalForEffect(item, ref) {
			t.Errorf("the CR 608.2b re-check refused a target that changed control after it was chosen")
		}
	})
}
