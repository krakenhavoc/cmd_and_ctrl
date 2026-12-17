package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_sibling_test.go — #6778. The generic recruit takes the
// candidate of a permanent that pays the most of what is still owed. A
// permanent taps once, so recruiting its smaller mana ability strands
// the rest, and a cost the board could pay was refused (seen on the
// wide table's group-hug deck under an Urborg, and with Fanatic of
// Rhonas).

const (
	testSiblingKaroo   = "test-6778-karoo-under-urborg"
	testSiblingForest  = "test-6778-forest-under-urborg"
	testSiblingFanatic = "test-6778-fanatic"
	testSiblingTomb    = "test-6778-ancient-tomb-under-urborg"
)

func withSiblingCatalog(t *testing.T) {
	t.Helper()
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testSiblingKaroo:
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{G}{U}", Label: "Add {G}{U}"},
				{TapCost: true, Produced: "{B}", Label: "Add {B}"},
			}
		case testSiblingForest:
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{G}", Label: "Add {G}"},
				{TapCost: true, Produced: "{B}", Label: "Add {B}"},
			}
		case testSiblingTomb:
			rider := func(*Game, uuid.UUID, uuid.UUID) error { return nil }
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{C}{C}", Label: "Add {C}{C}. 2 damage to you", Rider: rider, RiderSelfDamage: 2},
				{TapCost: true, Produced: "{B}", Label: "Add {B}"},
			}
		case testSiblingFanatic:
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{G}", Label: "Add {G}"},
				{TapCost: true, Produced: "{G}{G}{G}{G}", Label: "Add {G}{G}{G}{G}"},
			}
		}
		return nil
	})
}

// Simic Growth Chamber and a Forest, each also a Swamp under Urborg, pay
// {2}{G}: the Forest's {G} and the Chamber's {G}{U}. The enumerator offers
// the cast and the auto-tapped cast is paid.
func TestAutoTapRecruitsAPermanentsLargerManaAbility(t *testing.T) {
	withSiblingCatalog(t)
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	p := g.Seats[0]
	pushBattlefieldForTest(g, p.ID, "Simic Growth Chamber", "Land", testSiblingKaroo)
	pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", testSiblingForest)
	id := pushTypedCardToHandWithCost(p, "Kodama's Reach", "Sorcery", "{2}{G}")

	var ok bool
	g.ReadSnapshot(func() {
		ok = g.AutoTapTopUpForEffectExcluding(p.ID, costFor(t, "{2}{G}"), 0, ManaSpendContext{}, nil)
	})
	if !ok {
		t.Fatal("the affordability probe refuses {2}{G}")
	}
	if err := g.CastSpell(p.ID, id, CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("auto-tapped {2}{G}: %v", err)
	}
	if p.ManaPool.Total() != 0 {
		t.Errorf("post-spend pool = %+v, want empty", p.ManaPool)
	}
}

// The overshoot fit (#3604) must not swap the {G}{G}{G}{G} for the same
// creature's {G}: a lone Fanatic pays {2}.
func TestAutoTapOvershootFitKeepsAPermanentsLargerManaAbility(t *testing.T) {
	withSiblingCatalog(t)
	g := newActiveGame(t)
	p := g.Seats[0]
	pushBattlefieldForTest(g, p.ID, "Fanatic of Rhonas", "Creature — Snake Druid", testSiblingFanatic)

	if _, ok := g.AutoTapForCost(p.ID, costFor(t, "{2}"), 0); !ok {
		t.Error("a lone Fanatic of Rhonas does not pay {2}")
	}
}

// The second pass may take a dearer sibling: under Urborg, Ancient Tomb's
// painless {B} is recruited first, and only its {C}{C} (2 damage) beside
// a Swamp pays {3}. The pain budget still holds.
func TestAutoTapRecruitsADearerSiblingWhenNothingElsePays(t *testing.T) {
	withSiblingCatalog(t)
	g := newActiveGame(t)
	p := g.Seats[0]
	p.Life = 20
	pushBattlefieldForTest(g, p.ID, "Ancient Tomb", "Land", testSiblingTomb)
	pushBattlefieldForTest(g, p.ID, "Swamp", "Basic Land — Swamp", "")

	if _, ok := g.AutoTapForCost(p.ID, costFor(t, "{3}"), 0); !ok {
		t.Error("Ancient Tomb's {C}{C} and a Swamp do not pay {3}")
	}
	if _, ok := g.AutoTapForCost(p.ID, costFor(t, "{2}"), 0); !ok {
		t.Error("{2} is not paid")
	}
}
