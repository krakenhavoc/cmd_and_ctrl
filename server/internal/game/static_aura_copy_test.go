package game

import (
	"testing"

	"github.com/google/uuid"
)

// static_aura_copy_test.go — S9-10 (#6479): an Aura's static "Enchanted
// permanent is a <card>" (Ensoul Ring) is a layer-1 copy effect (CR 707.2,
// 613.1a) of a catalog card (CR 707.13) that follows the Aura (CR 611.3a)
// and is ordered by the Aura's timestamp (CR 613.7e).

const (
	staticCopyAuraOracle = "oracle-Ensoul Probe"
	staticCopyRingOracle = "oracle-Sol Probe"
)

func stubStaticAuraCopy(t *testing.T) {
	t.Helper()
	prev := CatalogLookup
	t.Cleanup(func() { CatalogLookup = prev })
	defs := map[string]*CardDef{
		staticCopyAuraOracle: {EnchantedIsCopyOf: &EnchantedCopy{OracleID: staticCopyRingOracle, Label: "Enchanted permanent is a Sol Probe."}},
	}
	CatalogLookup = func(key string) *CardDef { return defs[key] }
	withCatalogTargetSpec(t, func(string) *TargetSpec {
		return &TargetSpec{
			Mode:  "permanent",
			Zones: []ZoneKind{ZoneBattlefield},
			CardOK: func(_ *Game, _ uuid.UUID, c Card, _ ZoneKind) bool {
				return !c.IsLand()
			},
			Min: 1, Max: 1,
		}
	})
	withCatalogPool(t, Card{OracleID: staticCopyRingOracle, Name: "Sol Probe", TypeLine: "Artifact", ManaCost: "{1}"})
}

func staticCopyAura(g *Game, owner uuid.UUID) uuid.UUID {
	id := uuid.New()
	g.mu.Lock()
	g.Battlefield.Cards = append(g.Battlefield.Cards, Card{
		InstanceID: id, Name: "Ensoul Probe", TypeLine: "Enchantment — Aura",
		OracleID: staticCopyAuraOracle, Owner: owner, Controller: owner,
	})
	g.EmitEvent(Event{Kind: EventZoneMove, CardID: id, OldZone: ZoneHand, NewZone: ZoneBattlefield})
	g.mu.Unlock()
	return id
}

func TestStaticAuraCopyFollowsTheAura(t *testing.T) {
	stubStaticAuraCopy(t)
	g := newActiveGame(t)
	me := g.Seats[0]
	a := vanillaOnBattlefield(g, me.ID, "Grizzly Bears", "Creature — Bear", 2, 2)
	b := vanillaOnBattlefield(g, me.ID, "Hill Giant", "Creature — Giant", 3, 3)
	aura := staticCopyAura(g, me.ID)

	if c := copyProbe(t, g, a); c.Name != "Grizzly Bears" {
		t.Fatalf("an unattached Aura changed the Bears: %q", c.Name)
	}
	attachForTest(t, g, aura, a)
	c := copyProbe(t, g, a)
	if c.Name != "Sol Probe" || c.OracleID != staticCopyRingOracle || c.IsCreature() || !c.IsCopy() {
		t.Fatalf("the enchanted Bears is %q (%s, oracle %q, copy %v), want a copy of Sol Probe", c.Name, c.TypeLine, c.OracleID, c.IsCopy())
	}
	if own := OwnPrintedValues(c); own.Name != "Grizzly Bears" {
		t.Errorf("the card's own values are %q, want Grizzly Bears (CR 400.7 puts them back)", own.Name)
	}

	// Moved to the Giant: the Bears is itself again, the Giant a copy.
	attachForTest(t, g, aura, b)
	if c := copyProbe(t, g, a); c.Name != "Grizzly Bears" || !c.IsCreature() || c.IsCopy() {
		t.Errorf("the Bears after the Aura moved: %q copy %v", c.Name, c.IsCopy())
	}
	if c := copyProbe(t, g, b); c.Name != "Sol Probe" {
		t.Errorf("the Giant under the Aura is %q, want Sol Probe", c.Name)
	}

	// Unattached, the static applies to nothing.
	g.WithWriteLock(func() {
		if err := g.UnattachForEffect(aura); err != nil {
			t.Fatalf("unattach: %v", err)
		}
	})
	if c := copyProbe(t, g, b); c.Name != "Hill Giant" || c.IsCopy() {
		t.Errorf("the Giant after the Aura came off: %q copy %v", c.Name, c.IsCopy())
	}
}

// A later duration copy wins over the Aura's static (CR 613.7, timestamp
// order), and when it ends the Aura's copy is what is left.
func TestStaticAuraCopyIsOrderedByTimestamp(t *testing.T) {
	stubStaticAuraCopy(t)
	g := newActiveGame(t)
	me := g.Seats[0]
	a := vanillaOnBattlefield(g, me.ID, "Grizzly Bears", "Creature — Bear", 2, 2)
	other := vanillaOnBattlefield(g, me.ID, "Hill Giant", "Creature — Giant", 3, 3)
	aura := staticCopyAura(g, me.ID)
	attachForTest(t, g, aura, a)

	g.WithWriteLock(func() {
		v, _ := g.CopiableValuesForEffect(other)
		if !g.BecomeCopyForEffect(other, other, []uuid.UUID{a}, v, g.UntilEndOfTurnDuration(), "probe") {
			t.Fatal("BecomeCopyForEffect registered nothing")
		}
	})
	if c := copyProbe(t, g, a); c.Name != "Hill Giant" {
		t.Fatalf("a later duration copy lost to the Aura: %q", c.Name)
	}
	g.WithWriteLock(func() {
		g.ScopedEffects = nil
		g.layerVersion.Add(1)
	})
	if c := copyProbe(t, g, a); c.Name != "Sol Probe" {
		t.Errorf("with the duration copy gone the permanent is %q, want the Aura's Sol Probe", c.Name)
	}
}

// With no catalog card pool the clause has nothing to copy, and the
// permanent is itself.
func TestStaticAuraCopyWithNoPoolDoesNothing(t *testing.T) {
	stubStaticAuraCopy(t)
	prev := CatalogCardPool
	CatalogCardPool = nil
	t.Cleanup(func() { CatalogCardPool = prev })
	g := newActiveGame(t)
	me := g.Seats[0]
	a := vanillaOnBattlefield(g, me.ID, "Grizzly Bears", "Creature — Bear", 2, 2)
	aura := staticCopyAura(g, me.ID)
	attachForTest(t, g, aura, a)
	if c := copyProbe(t, g, a); c.Name != "Grizzly Bears" {
		t.Errorf("with no pool the Bears became %q", c.Name)
	}
}

// S9-10: a copy grant's split-second grant is merged into the composite
// definition, so the recipient grants it (The Misty Stepper).
func TestCopyGrantCarriesSplitSecondGrants(t *testing.T) {
	prev := CatalogLookup
	t.Cleanup(func() { CatalogLookup = prev })
	gr := SplitSecondGrant{YouCast: true, Label: "Spells you cast have split second."}
	defs := map[string]*CardDef{
		"oracle-Base":           {},
		GrantKey("probe/split"): {SplitSecondGrants: []SplitSecondGrant{gr}},
	}
	CatalogLookup = func(key string) *CardDef { return defs[key] }
	d := catalogDef(catalogKeyWithGrants("oracle-Base", []string{GrantKey("probe/split")}))
	if d == nil || len(d.SplitSecondGrants) != 1 || !d.SplitSecondGrants[0].YouCast {
		t.Fatalf("merged def's split-second grants = %+v, want the bundle's", d)
	}
}

// S9-10: a copy grant's "equal to its mana cost" row is one of the
// object's own rows (the bundle is merged into the composite key), and it
// is priced off the object's mana cost as a layer-6 grant's row is.
func TestCopyGrantRowCostsItsOwnersManaCost(t *testing.T) {
	prev := CatalogLookup
	t.Cleanup(func() { CatalogLookup = prev })
	prevActs := CatalogActivatedAbilities
	t.Cleanup(func() { CatalogActivatedAbilities = prevActs })
	row := ActivatedAbilityShape{Label: "Equip — its mana cost", Cost: AbilityCost{ManaFromSource: true}}
	defs := map[string]*CardDef{
		"oracle-Ogre":           {},
		GrantKey("probe/equip"): {Activated: []ActivatedAbilityShape{row}},
	}
	CatalogLookup = func(key string) *CardDef { return defs[key] }
	CatalogActivatedAbilities = func(key string) []ActivatedAbilityShape {
		if d := catalogDef(key); d != nil {
			return d.Activated
		}
		return nil
	}
	c := Card{Name: "Ogre", OracleID: "oracle-Ogre", ManaCost: "{2}{R}", GrantedAbilities: []string{GrantKey("probe/equip")}}
	rows := ActivatedAbilitiesForCard(c)
	if len(rows) != 1 || rows[0].Cost.Mana != "{2}{R}" {
		t.Fatalf("rows %+v, want one row costing {2}{R}", rows)
	}
	if defs[GrantKey("probe/equip")].Activated[0].Cost.Mana != "" {
		t.Error("the catalog's bundle row was written")
	}
}
