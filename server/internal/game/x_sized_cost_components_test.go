package game

import (
	"testing"

	"github.com/google/uuid"
)

// x_sized_cost_components_test.go — #5458 (S82): cost components whose
// size is the announced X.
//
//	107.3a If a spell or activated ability has a mana cost, alternative
//	       cost, additional cost, and/or activation cost with an {X},
//	       [-X], or X in it, and the value of X isn't defined by the text
//	       of that spell or ability, the controller of that spell or
//	       ability chooses and announces the value of X as part of casting
//	       the spell or activating the ability. ...
//
//   - "Sacrifice X Mountains" in an alternative cost (Firecat Blitz's
//     flashback): an alternative cost that includes X, so the X is
//     announced (CR 107.3b does not lock it at 0) and exactly X
//     permanents are named.
//   - "{X}, {T}, Exile an artifact card with mana value X from your
//     graveyard" (Osgir, the Reconstructor): the card named has mana value
//     X (CR 202.3), and X is read off it.

const (
	testSacXOracle  = "test-s82-sacrifice-x-alt"
	testExileXMVOrc = "test-s82-exile-mv-x"
)

func sacrificeXOffer() AlternativeCost {
	return AlternativeCost{
		Key: "blitz", Label: "{R}{R}, Sacrifice X Mountains", ManaCost: "{R}{R}",
		Sacrifice: &TargetSpec{
			Mode: "permanent", Label: "X Mountains", Zones: []ZoneKind{ZoneBattlefield}, Min: 1, Max: 1, CountFromX: true,
			CardOK: func(_ *Game, _ uuid.UUID, c Card, _ ZoneKind) bool { return c.HasSubtype("Mountain") },
		},
	}
}

func sacXTable(t *testing.T) (*Game, *Player, uuid.UUID, uuid.UUID, uuid.UUID, uuid.UUID) {
	t.Helper()
	withCatalogAlternativeCosts(t, altCostFor(testSacXOracle, sacrificeXOffer()))
	g := newActiveGame(t)
	me := g.Seats[0]
	spell := blastInHand(t, g, me, testSacXOracle)
	g.WithWriteLock(func() {
		for i := range me.Hand.Cards {
			if me.Hand.Cards[i].InstanceID == spell {
				me.Hand.Cards[i].ManaCost = "{X}{R}{R}"
			}
		}
	})
	land := func(typeLine string) uuid.UUID {
		c := NewCard(typeLine, me.ID)
		c.TypeLine, c.Controller = typeLine, me.ID
		g.Battlefield.PushTop(c)
		return c.InstanceID
	}
	return g, me, spell, land("Basic Land — Mountain"), land("Basic Land — Mountain"), land("Basic Land — Forest")
}

// CR 107.3a: the offer includes X, so the X announced is the number of
// Mountains named, and the spell carries it. Only {R}{R} is paid.
func TestAltCostSacrificeXNamesExactlyX(t *testing.T) {
	g, me, spell, m1, m2, _ := sacXTable(t)
	floatMana(me, "RR")
	if err := g.CastSpell(me.ID, spell, CastSpellParams{Strict: true, AlternativeCost: "blitz", XValue: 2, AltCostIDs: []uuid.UUID{m1, m2}}); err != nil {
		t.Fatalf("cast for the offer with X = 2: %v", err)
	}
	if g.Battlefield.Contains(m1) || g.Battlefield.Contains(m2) {
		t.Error("the two Mountains were not sacrificed")
	}
	item := g.StackMeta[spell]
	if item == nil || item.XValue != 2 {
		t.Fatalf("stack item = %+v, want X = 2", item)
	}
	if me.ManaPool.Total() != 0 {
		t.Errorf("pool = %v, want {R}{R} spent", me.ManaPool)
	}
}

// Refusals, nothing paid: a count that disagrees with X, a Forest, the
// same Mountain twice. X = 0 sacrifices nothing.
func TestAltCostSacrificeXRefusesAMismatchAndAllowsZero(t *testing.T) {
	g, me, spell, m1, m2, forest := sacXTable(t)
	floatMana(me, "RR")
	for name, p := range map[string]CastSpellParams{
		"one Mountain for X = 2":  {XValue: 2, AltCostIDs: []uuid.UUID{m1}},
		"two Mountains for X = 1": {XValue: 1, AltCostIDs: []uuid.UUID{m1, m2}},
		"a Forest":                {XValue: 1, AltCostIDs: []uuid.UUID{forest}},
		"the same Mountain twice": {XValue: 2, AltCostIDs: []uuid.UUID{m1, m1}},
	} {
		p.Strict, p.AlternativeCost = true, "blitz"
		if err := g.CastSpell(me.ID, spell, p); err == nil {
			t.Fatalf("%s: cast accepted", name)
		}
		if !g.Battlefield.Contains(m1) || !g.Battlefield.Contains(m2) || !g.Battlefield.Contains(forest) || me.ManaPool.Total() != 2 {
			t.Fatalf("%s: a refused cast paid something", name)
		}
	}
	if err := g.CastSpell(me.ID, spell, CastSpellParams{Strict: true, AlternativeCost: "blitz"}); err != nil {
		t.Fatalf("X = 0: %v", err)
	}
	if !g.Battlefield.Contains(m1) || !g.Battlefield.Contains(m2) {
		t.Error("X = 0 sacrificed a Mountain")
	}
	if item := g.StackMeta[spell]; item == nil || item.XValue != 0 {
		t.Fatalf("stack item = %+v, want X = 0", item)
	}
}

// The X ceiling is the Mountains the caster could name.
func TestAltCostSacrificeXCeilingIsTheBoard(t *testing.T) {
	g, me, spell, _, _, _ := sacXTable(t)
	offer := sacrificeXOffer()
	var ceiling int
	var payable bool
	g.WithWriteLock(func() {
		ceiling = g.AltCostXCeilingForEffect(me.ID, spell, &offer)
		payable = g.AlternativeCostPayableLocked(me.ID, spell, &offer)
	})
	if ceiling != 2 || !payable {
		t.Errorf("ceiling %d payable %v, want 2 and payable", ceiling, payable)
	}
}

func exileMVXAbility() ActivatedAbilityShape {
	return ActivatedAbilityShape{
		Label: "{X}, {T}, Exile an artifact card with mana value X from your graveyard: Draw a card.",
		Cost: AbilityCost{Mana: "{X}", Tap: true, ExileCards: &ExileCost{
			N: 1, Label: "an artifact card with mana value X", From: ZoneGraveyard,
			Match: func(c Card) bool { return c.IsArtifact() }, ManaValueX: true,
		}},
	}
}

func exileMVXTable(t *testing.T) (*Game, *Player, uuid.UUID, uuid.UUID, uuid.UUID) {
	t.Helper()
	stubActivatedFor(t, testExileXMVOrc, exileMVXAbility())
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	me := g.Seats[0]
	src := pushGateCard(g, "Test Reconstructor", "Creature — Giant", testExileXMVOrc, me.ID)
	gy := func(name, typeLine, cost string) uuid.UUID {
		c := NewCard(name, me.ID)
		c.TypeLine, c.ManaCost = typeLine, cost
		me.Graveyard.PushTop(c)
		return c.InstanceID
	}
	return g, me, src, gy("Three Rock", "Artifact", "{3}"), gy("Three Bear", "Creature — Bear", "{1}{G}{G}")
}

// The card named IS the announcement: X is its mana value (CR 202.3),
// whatever X the payload carried, and the {X} is paid at that value.
func TestExileManaValueXReadsXOffTheCard(t *testing.T) {
	g, me, src, rock, _ := exileMVXTable(t)
	floatMana(me, "CCCC")
	if err := g.ActivateCatalogAbility(me.ID, src, 0, ActivateAbilityParams{Strict: true, XValue: 3, ExileIDs: []uuid.UUID{rock}}); err != nil {
		t.Fatalf("activate naming a three-mana artifact: %v", err)
	}
	if me.Graveyard.Contains(rock) {
		t.Error("the artifact card was not exiled")
	}
	if me.ManaPool.Total() != 1 {
		t.Errorf("pool = %v, want {3} spent and one left", me.ManaPool)
	}
}

// Refusals, nothing paid: a card that is not an artifact, no card at all,
// two cards, and a pool that can't pay the card's mana value.
func TestExileManaValueXRefusals(t *testing.T) {
	g, me, src, rock, bear := exileMVXTable(t)
	floatMana(me, "CC")
	for name, p := range map[string]ActivateAbilityParams{
		"a creature card":          {XValue: 3, ExileIDs: []uuid.UUID{bear}},
		"no card":                  {XValue: 0},
		"two cards":                {XValue: 3, ExileIDs: []uuid.UUID{rock, bear}},
		"a pool short of the {3}":  {XValue: 3, ExileIDs: []uuid.UUID{rock}},
		"an X below the card's MV": {XValue: 2, ExileIDs: []uuid.UUID{rock}},
	} {
		p.Strict = true
		if err := g.ActivateCatalogAbility(me.ID, src, 0, p); err == nil {
			t.Fatalf("%s: activation accepted", name)
		}
		if !me.Graveyard.Contains(rock) || !me.Graveyard.Contains(bear) || me.ManaPool.Total() != 2 || findBattlefieldCard(g, src).Tapped {
			t.Fatalf("%s: a refused activation paid something", name)
		}
	}
}

func TestExileManaValueXDemandsX(t *testing.T) {
	if !exileMVXAbility().Cost.DemandsX() {
		t.Error("an exile-with-mana-value-X cost does not demand X")
	}
}
