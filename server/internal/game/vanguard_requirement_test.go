package game

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"
)

// A vanguard's printed "Requirement —" line (Ral's Vanguard: only instant,
// sorcery and land cards in the starting deck) decides whether a seat is
// dealt it (vanguard_requirement.go, S82 GAP7 f225).

const (
	vanguardKeyRequires = "test-vanguard-requires-spells-and-lands"
	vanguardKeyFree     = "test-vanguard-free"
)

func requirementGame(t *testing.T, typeLines ...string) *Game {
	t.Helper()
	withCatalogDefs(t, map[string]*CardDef{
		vanguardKeyRequires: {VanguardRequirement: VanguardRequireOnlyInstantsSorceriesLands},
		vanguardKeyFree:     {},
	})
	prev := VanguardCards
	VanguardCards = fakeVanguards{
		vanguardTemplate("Requiring Avatar", vanguardKeyRequires, 1, -5),
		vanguardTemplate("Free Avatar", vanguardKeyFree, 0, 0),
	}
	t.Cleanup(func() { VanguardCards = prev })
	g := NewGame()
	on := true
	if err := g.UpdateSettings(uuid.Nil, SettingsPatch{Vanguard: &on}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	for i, tl := range typeLines {
		deck := buildTestDeck(fmt.Sprintf("Commander %d", i+1))
		for j := range deck {
			deck[j].TypeLine = tl
		}
		if _, err := g.AddPlayer(fmt.Sprintf("P%d", i+1), deck); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(5, 6))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	return g
}

func TestVanguardRequirementIsDealtOnlyToADeckThatMeetsIt(t *testing.T) {
	// Seat 0: only lands. Seat 1: creatures. Seat 2: instants and sorceries only.
	for trial := 0; trial < 6; trial++ {
		g := requirementGame(t, "Basic Land", "Creature — Bear", "Instant")
		for _, p := range g.Seats {
			v, ok := g.VanguardOf(p.ID)
			if !ok {
				t.Fatalf("seat %d has no vanguard", p.Seat)
			}
			if p.Seat == 1 && v.OracleID == vanguardKeyRequires {
				t.Fatalf("a deck of creatures was dealt the requiring vanguard")
			}
		}
	}
}

func TestVanguardRequirementIsMetByALandAndSpellDeck(t *testing.T) {
	g := requirementGame(t, "Basic Land", "Basic Land")
	met := 0
	for _, p := range g.Seats {
		if v, ok := g.VanguardOf(p.ID); ok && v.OracleID == vanguardKeyRequires {
			met++
		}
	}
	if met != 1 {
		t.Errorf("%d seats were dealt the requiring vanguard, want 1 (the pool deals each card once)", met)
	}
}

func TestVanguardRequirementOfAnUnknownKeyIsMetByNoDeck(t *testing.T) {
	withCatalogDefs(t, map[string]*CardDef{vanguardKeyRequires: {VanguardRequirement: "no-such-requirement"}})
	g := NewGame()
	p := &Player{Library: newZone(ZoneLibrary, uuid.Nil)}
	if g.vanguardRequirementMetLocked(vanguardTemplate("X", vanguardKeyRequires, 0, 0), p) {
		t.Error("an unknown requirement key was met")
	}
}
