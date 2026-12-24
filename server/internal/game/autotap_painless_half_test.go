package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_painless_half_test.go — #7919 (tap35). A painland, a Talisman, Grand
// Coliseum and Tarnished Citadel each have a painless {C} ability beside
// the coloured one that deals damage. The coloured pass books the painful
// half for a pip another source in the same plan could pay, so the
// permanent's {C} never reaches the generic it would pay for free.

const (
	testPainHalfTalisman   = "test-tap35-talisman-of-impulse"
	testPainHalfConfluence = "test-tap35-mana-confluence"
	testPainHalfCitadel    = "test-tap35-tarnished-citadel"
	testPainHalfTreasure   = "test-tap35-treasure"
	testPainHalfColiseum   = "test-tap35-grand-coliseum"
	testPainHalfConviction = "test-tap35-talisman-of-conviction"
	testPainHalfMountain   = "test-tap35-mountain"
	testPainHalfPlains     = "test-tap35-plains"
)

// painHalfTable is a two-seat game in seat 0's main phase with the
// shapes above wired in. Each rider deals its damage, so life lost is
// what the payment spent.
func painHalfTable(t *testing.T) (*Game, *Player) {
	t.Helper()
	damage := func(n int) func(*Game, uuid.UUID, uuid.UUID) error {
		return func(g *Game, controller, _ uuid.UUID) error {
			if p := g.playerByIDLocked(controller); p != nil {
				p.Life -= n
			}
			return nil
		}
	}
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testPainHalfTalisman:
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{C}", Label: "Add {C}"},
				{TapCost: true, Produced: "{R|G}", Label: "Add {R} or {G}. 1 damage to you", Rider: damage(1), RiderSelfDamage: 1},
			}
		case testPainHalfConviction:
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{C}", Label: "Add {C}"},
				{TapCost: true, Produced: "{R|W}", Label: "Add {R} or {W}. 1 damage to you", Rider: damage(1), RiderSelfDamage: 1},
			}
		case testPainHalfColiseum:
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{C}", Label: "Add {C}"},
				{TapCost: true, Produced: "{W|U|B|R|G}", Label: "Add one mana of any color. 1 damage to you", Rider: damage(1), RiderSelfDamage: 1},
			}
		case testPainHalfCitadel:
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{C}", Label: "Add {C}"},
				{TapCost: true, Produced: "{W|U|B|R|G}", Label: "Add one mana of any color. 3 damage to you", Rider: damage(3), RiderSelfDamage: 3},
			}
		case testPainHalfConfluence:
			return []ManaAbilityShape{{TapCost: true, LifeCost: 1, Produced: "{W|U|B|R|G}", Label: "{T}, Pay 1 life: Add one mana of any color."}}
		case testPainHalfTreasure:
			return []ManaAbilityShape{{TapCost: true, SacrificeCost: true, Produced: "{W|U|B|R|G}", Label: "{T}, Sacrifice: Add one mana of any color"}}
		case testPainHalfMountain:
			return []ManaAbilityShape{{TapCost: true, Produced: "{R}", Label: "Add {R}"}}
		case testPainHalfPlains:
			return []ManaAbilityShape{{TapCost: true, Produced: "{W}", Label: "Add {W}"}}
		}
		return nil
	})
	g := newActiveGame(t)
	toMainPhase(t, g)
	p := g.Seats[0]
	p.Hand.Cards = nil
	return g, p
}

// Seed 3535001's shape (round 4): Talisman of Impulse and City of Brass
// pay {1}{G}. The Talisman's {G} and the City's mana cost 2 life; the
// City's {G} and the Talisman's {C} cost 1. Mana Confluence stands in for
// City of Brass (both are one any-colour mana for 1 life).
func TestAutoTapPaysAGenericWithATalismansPainlessHalf(t *testing.T) {
	g, p := painHalfTable(t)
	talisman := pushBattlefieldForTest(g, p.ID, "Talisman of Impulse", "Artifact", testPainHalfTalisman)
	confluence := pushBattlefieldForTest(g, p.ID, "Mana Confluence", "Land", testPainHalfConfluence)
	life := p.Life

	if err := castAutoTapped(g, p, "{1}{G}"); err != nil {
		t.Fatalf("auto-tapped {1}{G}: %v", err)
	}
	keepCostedTapped(t, g, map[string]uuid.UUID{"Talisman of Impulse": talisman, "Mana Confluence": confluence}, nil)
	if lost := life - p.Life; lost != 1 {
		t.Errorf("lost %d life, want 1: the Talisman's {C} pays the {1} and Mana Confluence the {G}", lost)
	}
}

// The same with two painful any-colour lands: Grand Coliseum and Mana
// Confluence pay {1}{R} for 1 life, the Coliseum's {C} paying the {1}.
func TestAutoTapPaysAGenericWithGrandColiseumsPainlessHalf(t *testing.T) {
	g, p := painHalfTable(t)
	pushBattlefieldForTest(g, p.ID, "Grand Coliseum", "Land", testPainHalfColiseum)
	pushBattlefieldForTest(g, p.ID, "Mana Confluence", "Land", testPainHalfConfluence)
	life := p.Life

	if err := castAutoTapped(g, p, "{1}{R}"); err != nil {
		t.Fatalf("auto-tapped {1}{R}: %v", err)
	}
	if lost := life - p.Life; lost != 1 {
		t.Errorf("lost %d life, want 1", lost)
	}
}

// Seed 3536000's shape (round 5): Tarnished Citadel and two Treasures pay
// {2}{R}. Both Treasures are spent either way, so one of them pays the
// {R} and the Citadel's {C} a generic: no life, where the plan paid the
// {R} with the Citadel's 3 damage.
func TestAutoTapLetsATreasureItSpendsAnywayPayTheColourOverTarnishedCitadel(t *testing.T) {
	g, p := painHalfTable(t)
	pushBattlefieldForTest(g, p.ID, "Tarnished Citadel", "Land", testPainHalfCitadel)
	pushBattlefieldForTest(g, p.ID, "Treasure", "Token Artifact — Treasure", testPainHalfTreasure)
	pushBattlefieldForTest(g, p.ID, "Treasure", "Token Artifact — Treasure", testPainHalfTreasure)
	life := p.Life

	if err := castAutoTapped(g, p, "{2}{R}"); err != nil {
		t.Fatalf("auto-tapped {2}{R}: %v", err)
	}
	if lost := life - p.Life; lost != 0 {
		t.Errorf("lost %d life, want 0: a Treasure pays the {R}", lost)
	}
}

// The guard: where only the painful half can pay the colour, it still
// does. Talisman of Impulse and a Mountain pay {G}{R}: the Talisman's {G}
// costs its 1 life.
func TestAutoTapStillPaysATalismansColourWhenNothingElseMakesIt(t *testing.T) {
	g, p := painHalfTable(t)
	pushBattlefieldForTest(g, p.ID, "Talisman of Impulse", "Artifact", testPainHalfTalisman)
	pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", testPainHalfMountain)
	life := p.Life

	if err := castAutoTapped(g, p, "{G}{R}"); err != nil {
		t.Fatalf("auto-tapped {G}{R}: %v", err)
	}
	if lost := life - p.Life; lost != 1 {
		t.Errorf("lost %d life, want 1", lost)
	}
}

// #7920: seed 3535001's other shape (round 11, 3 life): a Mountain and Grand
// Coliseum pay {1} with Lightning Bolt held. The Mountain is tapped, so
// the Bolt's {R} can come only from the Coliseum's 1 damage. The
// Coliseum's {C} pays the {1} and the Mountain stays for the Bolt.
func TestAutoTapPaysAGenericWithAPainlessHalfToKeepAFreeColourForAHeldCard(t *testing.T) {
	g, p := painHalfTable(t)
	mountain := pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", testPainHalfMountain)
	coliseum := pushBattlefieldForTest(g, p.ID, "Grand Coliseum", "Land", testPainHalfColiseum)
	pushHandSpell(p, "Lightning Bolt", "Instant", "{R}")

	if err := castAutoTapped(g, p, "{1}"); err != nil {
		t.Fatalf("auto-tapped {1}: %v", err)
	}
	keepCostedTapped(t, g, map[string]uuid.UUID{"Grand Coliseum": coliseum}, map[string]uuid.UUID{"Mountain": mountain})
}

// #7920: seed 3535002's shape (round 5): Plains ×2, a Mountain, Talisman of
// Conviction and Tarnished Citadel pay {2}{W} with a {W} card held. Two
// Plains and the Mountain leave the held {W} to the Talisman's or the
// Citadel's damage; the Talisman's {C} in a Plains' place keeps a Plains.
func TestAutoTapSpendsATalismansPainlessHalfBeforeTheLastFreeSourceOfAHeldColour(t *testing.T) {
	g, p := painHalfTable(t)
	plainsA := pushBattlefieldForTest(g, p.ID, "Plains", "Basic Land — Plains", testPainHalfPlains)
	plainsB := pushBattlefieldForTest(g, p.ID, "Plains", "Basic Land — Plains", testPainHalfPlains)
	pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", testPainHalfMountain)
	pushBattlefieldForTest(g, p.ID, "Tarnished Citadel", "Land", testPainHalfCitadel)
	talisman := pushBattlefieldForTest(g, p.ID, "Talisman of Conviction", "Artifact", testPainHalfConviction)
	pushHandSpell(p, "Swords to Plowshares", "Instant", "{W}")

	if err := castAutoTapped(g, p, "{2}{W}"); err != nil {
		t.Fatalf("auto-tapped {2}{W}: %v", err)
	}
	if !tappedForTest(g, talisman) {
		t.Error("Talisman of Conviction was not tapped for its {C}")
	}
	if tappedForTest(g, plainsA) && tappedForTest(g, plainsB) {
		t.Error("both Plains were tapped; one should stay for the held {W}")
	}
}
