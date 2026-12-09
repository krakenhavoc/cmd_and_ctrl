package game

import (
	"testing"

	"github.com/google/uuid"
)

// spell_becomes_test.go — S82 GAP11 seam S11-02 (#6479, ADR 0238): a spell
// that becomes another card on the stack, and a card that becomes another
// card for the rest of the game.

func becomesTable(t *testing.T) (*Game, *Player) {
	t.Helper()
	clover := poolCard("Lucky Clover", "Artifact", "{2}")
	bolt := poolCard("Lightning Bolt", "Instant", "{R}")
	withCatalogPool(t, clover, bolt)
	g := newActiveGame(t)
	advanceToMain(t, g)
	return g, g.Seats[g.Turn.ActiveSeat]
}

func becomesFind(g *Game, id uuid.UUID) (Card, ZoneKind) { return castAsFind(g, id) }

func TestSpellBecomesCopyStaysTheCopyAsThePermanentOnly(t *testing.T) {
	g, me := becomesTable(t)
	bears := NewCard("Grizzly Bears", me.ID)
	bears.OracleID, bears.TypeLine, bears.ManaCost = "oracle-Grizzly Bears", "Creature — Bear", "{1}{G}"
	bears.Power, bears.Toughness, bears.PrintedPTKnown = 2, 2, true
	g.Battlefield.PushTop(bears)
	giant := seedHandCard(me, "Hill Giant", "oracle-Hill Giant", "Creature — Giant", "{3}{R}")
	if err := g.CastSpell(me.ID, giant.InstanceID, CastSpellParams{}); err != nil {
		t.Fatal(err)
	}
	var ok bool
	g.WithWriteLock(func() {
		v, _ := g.CopiableValuesForEffect(bears.InstanceID)
		ok = g.SpellBecomesCopyForEffect(giant.InstanceID, v, bears)
	})
	if !ok {
		t.Fatal("the spell did not become a copy")
	}
	c, zone := becomesFind(g, giant.InstanceID)
	if zone != ZoneStack || c.Name != "Grizzly Bears" || c.CastAs == nil || c.CastAs.Own.Name != "Hill Giant" {
		t.Fatalf("on the stack: %q in %s, record %+v", c.Name, zone, c.CastAs)
	}
	resolveTop(t, g)
	c, zone = becomesFind(g, giant.InstanceID)
	if zone != ZoneBattlefield || c.Name != "Grizzly Bears" || c.Power != 2 {
		t.Fatalf("CR 400.7a: the permanent is %q (%d) in %s, want the Grizzly Bears copy", c.Name, c.Power, zone)
	}
	if err := g.MoveCardByID(ZoneRef{Kind: ZoneBattlefield}, ZoneRef{Kind: ZoneGraveyard, Owner: me.ID}, giant.InstanceID); err != nil {
		t.Fatal(err)
	}
	if c, _ = becomesFind(g, giant.InstanceID); c.Name != "Hill Giant" || c.CastAs != nil {
		t.Fatalf("CR 400.7: in the graveyard it is %q (record %+v)", c.Name, c.CastAs)
	}
}

func TestSpellBecomesCatalogCardLeavesTheStackAsItself(t *testing.T) {
	g, me := becomesTable(t)
	shock := seedHandCard(me, "Shock", "oracle-Shock", "Instant", "{R}")
	if err := g.CastSpell(me.ID, shock.InstanceID, CastSpellParams{XValue: 0}); err != nil {
		t.Fatal(err)
	}
	var ok bool
	g.WithWriteLock(func() {
		g.StackMeta[shock.InstanceID].Modes = []int{1}
		ok = g.SpellBecomesCatalogCardForEffect(shock.InstanceID, "oracle-Lightning Bolt", true, uuid.Nil, "test")
	})
	if !ok {
		t.Fatal("the spell did not become Lightning Bolt")
	}
	c, _ := becomesFind(g, shock.InstanceID)
	if c.Name != "Lightning Bolt" || c.OracleID != "oracle-Lightning Bolt" {
		t.Fatalf("on the stack it is %q (%s)", c.Name, c.OracleID)
	}
	g.WithWriteLock(func() {
		if m := g.StackMeta[shock.InstanceID].Modes; m != nil {
			t.Errorf("the modes of the old text were kept: %v", m)
		}
	})
	if err := g.MoveCardByID(ZoneRef{Kind: ZoneStack}, ZoneRef{Kind: ZoneGraveyard, Owner: me.ID}, shock.InstanceID); err != nil {
		t.Fatal(err)
	}
	if c, _ = becomesFind(g, shock.InstanceID); c.Name != "Shock" || c.CastAs != nil {
		t.Fatalf("CR 400.7: in the graveyard it is %q", c.Name)
	}
	g.WithWriteLock(func() {
		if g.SpellBecomesCatalogCardForEffect(shock.InstanceID, "oracle-Lightning Bolt", true, uuid.Nil, "test") {
			t.Error("a card that is no longer a spell became Lightning Bolt")
		}
	})
}

func TestSpellBecomesCatalogCardThatIsUnknownChangesNothing(t *testing.T) {
	g, me := becomesTable(t)
	shock := seedHandCard(me, "Shock", "oracle-Shock", "Instant", "{R}")
	if err := g.CastSpell(me.ID, shock.InstanceID, CastSpellParams{}); err != nil {
		t.Fatal(err)
	}
	g.WithWriteLock(func() {
		if g.SpellBecomesCatalogCardForEffect(shock.InstanceID, "oracle-nothing", true, uuid.Nil, "test") {
			t.Error("became a card the catalog does not have")
		}
	})
	if c, _ := becomesFind(g, shock.InstanceID); c.Name != "Shock" || c.CastAs != nil {
		t.Fatalf("changed to %q", c.Name)
	}
}

func TestKeptTargetsUnderLaysOldTargetsIntoTheNewSlots(t *testing.T) {
	a, b, s := uuid.New(), uuid.New(), uuid.New()
	old := []TargetRef{
		{Kind: TargetSelf},
		{Kind: TargetCard, ID: a, Mode: 1, Slot: 2},
		{Kind: TargetPlayer, ID: b, Mode: 0, Slot: 3},
		{Kind: TargetCard, ID: s, Splice: 1},
	}
	steps := []AnnouncedClause{{Mode: 0, Slot: 0, Clause: TargetClause{Min: 1, Max: 1}}}
	got := keptTargetsUnder(steps, old)
	if len(got) != 2 || got[0].ID != a || got[0].Mode != 0 || got[0].Slot != 0 || got[1].ID != s || got[1].Splice != 1 {
		t.Fatalf("kept %+v, want the first target in slot 0 and the spliced one", got)
	}
	if got := keptTargetsUnder(nil, old); len(got) != 1 || got[0].ID != s {
		t.Fatalf("an untargeted text kept %+v", got)
	}
	two := []AnnouncedClause{{Slot: 0, Clause: TargetClause{Min: 1, Max: 1}}, {Slot: 1, Clause: TargetClause{Min: 0, Max: 0}}}
	if got := keptTargetsUnder(two, old[:3]); len(got) != 2 || got[1].ID != b || got[1].Slot != 1 {
		t.Fatalf("two slots kept %+v", got)
	}
}

func withBecomesCost(t *testing.T, oracle string, branches ...AdditionalCost) {
	t.Helper()
	prev := CatalogAdditionalCost
	CatalogAdditionalCost = func(key string) *AdditionalCost {
		if key == oracle {
			return &AdditionalCost{Either: branches}
		}
		if prev != nil {
			return prev(key)
		}
		return nil
	}
	t.Cleanup(func() { CatalogAdditionalCost = prev })
}

func TestBranchBecomesTheCardForTheRestOfTheGameInAllZones(t *testing.T) {
	g, me := becomesTable(t)
	withBecomesCost(t, "oracle-Banned",
		AdditionalCost{Key: "bolt", Label: "Pay {0}", ManaCost: "{0}", BecomesForRestOfGame: "oracle-Lightning Bolt"},
		AdditionalCost{Key: "clover", Label: "Pay {2}", ManaCost: "{2}", BecomesForRestOfGame: "oracle-Lucky Clover"},
	)
	banned := seedHandCard(me, "Banned", "oracle-Banned", "Sorcery", "{1}")
	branch := 1
	if err := g.CastSpell(me.ID, banned.InstanceID, CastSpellParams{CostBranch: &branch}); err != nil {
		t.Fatal(err)
	}
	c, zone := becomesFind(g, banned.InstanceID)
	if zone != ZoneStack || c.Name != "Lucky Clover" || c.CastAs == nil || !c.CastAs.RestOfGame || c.CastAs.Own.Name != "Banned" {
		t.Fatalf("on the stack: %q in %s, record %+v", c.Name, zone, c.CastAs)
	}
	g.WithWriteLock(func() {
		if tally := g.SpellsCastThisTurn[me.ID]; tally.Noncreature != 1 || tally.Total != 1 {
			t.Errorf("tally %+v", tally)
		}
	})
	resolveTop(t, g)
	if c, zone = becomesFind(g, banned.InstanceID); zone != ZoneBattlefield || c.Name != "Lucky Clover" {
		t.Fatalf("resolved: %q in %s", c.Name, zone)
	}
	for _, hop := range []struct{ from, to ZoneRef }{
		{ZoneRef{Kind: ZoneBattlefield}, ZoneRef{Kind: ZoneGraveyard, Owner: me.ID}},
		{ZoneRef{Kind: ZoneGraveyard, Owner: me.ID}, ZoneRef{Kind: ZoneExile}},
		{ZoneRef{Kind: ZoneExile}, ZoneRef{Kind: ZoneHand, Owner: me.ID}},
		{ZoneRef{Kind: ZoneHand, Owner: me.ID}, ZoneRef{Kind: ZoneLibrary, Owner: me.ID}},
	} {
		if err := g.MoveCardByID(hop.from, hop.to, banned.InstanceID); err != nil {
			t.Fatal(err)
		}
		if c, zone = becomesFind(g, banned.InstanceID); zone != hop.to.Kind || c.Name != "Lucky Clover" || c.ManaCost != "{2}" {
			t.Fatalf("in %s it is %q %q, want Lucky Clover", zone, c.Name, c.ManaCost)
		}
	}
	_, restored := roundTrip(t, g)
	if c, zone = becomesFind(restored, banned.InstanceID); zone != ZoneLibrary || c.Name != "Lucky Clover" || c.CastAs == nil || !c.CastAs.RestOfGame {
		t.Fatalf("restored: %q in %s record %+v", c.Name, zone, c.CastAs)
	}
}

func TestBranchWithoutACardCastsTheCardItself(t *testing.T) {
	g, me := becomesTable(t)
	withBecomesCost(t, "oracle-Banned",
		AdditionalCost{Key: "a", Label: "Pay {0}", ManaCost: "{0}"},
		AdditionalCost{Key: "b", Label: "Pay {1}", ManaCost: "{1}"},
	)
	banned := seedHandCard(me, "Banned", "oracle-Banned", "Sorcery", "{1}")
	branch := 0
	if err := g.CastSpell(me.ID, banned.InstanceID, CastSpellParams{CostBranch: &branch}); err != nil {
		t.Fatal(err)
	}
	if c, _ := becomesFind(g, banned.InstanceID); c.Name != "Banned" || c.CastAs != nil {
		t.Fatalf("became %q", c.Name)
	}
}
