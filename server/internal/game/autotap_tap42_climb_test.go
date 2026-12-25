package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tap42_climb_test.go — tap42 (#8092): four Islands, Prismatic
// Lens and Treasure Vault pay a {2}{U} with a {U}{U} and a {U} card held.
// The plan tapped two Islands and the Lens's {C}, which keeps the two held
// cards payable one at a time but not together; an Island, the Lens and
// the Vault's {C} leave three Islands and keep both castable together.

const (
	testTap42Island = "test-tap42-island"
	testTap42Lens   = "test-tap42-prismatic-lens"
	testTap42Vault  = "test-tap42-treasure-vault"
)

// tap42ClimbTable is seat 0's precombat main with four Islands,
// Prismatic Lens and Treasure Vault. It returns the Islands and the Vault.
func tap42ClimbTable(t *testing.T) (*Game, *Player, []uuid.UUID, uuid.UUID) {
	t.Helper()
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testTap42Island:
			return []ManaAbilityShape{{TapCost: true, Produced: "{U}", Label: "Add {U}"}}
		case testTap42Lens:
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{C}", Label: "Add {C}"},
				{TapCost: true, ManaCost: "{1}", Produced: "{W|U|B|R|G}", Label: "{1}, {T}: Add one mana of any color"},
			}
		case testTap42Vault:
			return []ManaAbilityShape{{TapCost: true, Produced: "{C}", Label: "Add {C}"}}
		}
		return nil
	})
	// The Vault's other ability makes it a utility land (Keep, #6690).
	stubActivatedFor(t, testTap42Vault, ActivatedAbilityShape{
		Label:  "{X}{X}, {T}, Sacrifice Treasure Vault: Create X Treasure tokens.",
		Cost:   AbilityCost{Tap: true},
		Effect: func(*Game, *StackItem) error { return nil },
	})
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	p := g.Seats[0]
	var islands []uuid.UUID
	for i := 0; i < 4; i++ {
		islands = append(islands, pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testTap42Island))
	}
	pushBattlefieldForTest(g, p.ID, "Prismatic Lens", "Artifact", testTap42Lens)
	vault := pushBattlefieldForTest(g, p.ID, "Treasure Vault", "Artifact Land", testTap42Vault)
	return g, p, islands, vault
}

// Seed 41414013 turn 24 (tap41's audit): Quicksilver Behemoth at {2}{U}
// with Counterspell and a {U} card held.
func TestAutoTapKeepsAUUAndAUCastableTogether(t *testing.T) {
	g, p, islands, vault := tap42ClimbTable(t)
	counter := pushHandSpell(p, "Counterspell", "Instant", "{U}{U}")
	opt := pushHandSpell(p, "Opt", "Instant", "{U}")
	if err := castAutoTapped(g, p, "{2}{U}"); err != nil {
		t.Fatalf("auto-tapped {2}{U}: %v", err)
	}
	if n := untappedOf(g, islands); n != 3 {
		t.Errorf("%d Islands left untapped (Vault tapped %v), want 3 so Counterspell and Opt are castable together",
			n, tappedNames(g, p.ID)[vault])
	}
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("%d mana floating, want none", n)
	}
	for _, id := range []uuid.UUID{counter, opt} {
		if err := g.CastSpell(p.ID, id, CastSpellParams{Strict: true, AutoTap: true}); err != nil {
			t.Fatalf("held card cast afterwards: %v", err)
		}
	}
}

// The guard (#6690): with nothing held the Vault stays untapped.
func TestAutoTapKeepsTheVaultUntappedWithNothingHeld(t *testing.T) {
	g, p, _, vault := tap42ClimbTable(t)
	if err := castAutoTapped(g, p, "{2}{U}"); err != nil {
		t.Fatalf("auto-tapped {2}{U}: %v", err)
	}
	if tappedNames(g, p.ID)[vault] {
		t.Error("Treasure Vault tapped with nothing held; the Islands and the Lens pay")
	}
}
