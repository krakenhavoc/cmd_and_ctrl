package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tap43_generic_test.go — tap43 (#8106): a generic cost beside a
// Grixis mana base, with a held commander that prints every colour the
// lands make. Leaving out one red source lets the planner take a
// blue-black land beside the other, which scores the same, and coverage
// counted every land as a source of a needed colour, so the held-cards
// climb never reached the two blue-black lands that keep three red for
// Lightning Bolt and {R}{R} together.

const (
	testTap43Mountain = "test-tap43-mountain"
	testTap43Marsh    = "test-tap43-smoldering-marsh"
	testTap43Slough   = "test-tap43-canyon-slough"
	testTap43Catacomb = "test-tap43-drowned-catacomb"
	testTap43Pools    = "test-tap43-fetid-pools"
	testTap43Orchard  = "test-tap43-exotic-orchard"
)

func tap43Table(t *testing.T) (*Game, *Player) {
	t.Helper()
	g, p := twinsTable(t)
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testTap43Mountain:
			return []ManaAbilityShape{{TapCost: true, Produced: "{R}", Label: "Add {R}"}}
		case testTap43Marsh, testTap43Slough:
			return []ManaAbilityShape{{TapCost: true, Produced: "{B|R}", Label: "Add {B} or {R}"}}
		case testTap43Catacomb, testTap43Pools:
			return []ManaAbilityShape{{TapCost: true, Produced: "{U|B}", Label: "Add {U} or {B}"}}
		case testTap43Orchard:
			return []ManaAbilityShape{{TapCost: true, Produced: "{W|U|B|R|G}", Label: "Add one mana of any color"}}
		}
		return nil
	})
	return g, p
}

// tap43Board is seed 4343205's board at round 12: six untapped lands, three
// of them red, two blue-black and Exotic Orchard. It returns the red ones.
func tap43Board(g *Game, p *Player) []uuid.UUID {
	red := []uuid.UUID{
		pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", testTap43Mountain),
		pushBattlefieldForTest(g, p.ID, "Smoldering Marsh", "Land — Swamp Mountain", testTap43Marsh),
		pushBattlefieldForTest(g, p.ID, "Canyon Slough", "Land — Swamp Mountain", testTap43Slough),
	}
	pushBattlefieldForTest(g, p.ID, "Drowned Catacomb", "Land", testTap43Catacomb)
	pushBattlefieldForTest(g, p.ID, "Fetid Pools", "Land — Island Swamp", testTap43Pools)
	pushBattlefieldForTest(g, p.ID, "Exotic Orchard", "Land", testTap43Orchard)
	return red
}

// Seed 4343205 (tap43, round 12): Rakdos Signet's {2} with Lightning Bolt,
// Jaya's Immolating Inferno and Gut Shot in hand and Kess, Dissident Mage
// {5}{U}{B}{R} held. The engine tapped the Mountain and Smoldering Marsh,
// leaving two red sources for {R} and {R}{R}. Drowned Catacomb and Fetid
// Pools pay the same {2} and keep all three red lands and the Orchard.
func TestAutoTapGenericCostKeepsTheRedSourcesBesideAHeldCommander(t *testing.T) {
	g, p := tap43Table(t)
	red := tap43Board(g, p)
	pushHandSpell(p, "Lightning Bolt", "Instant", "{R}")
	pushHandSpell(p, "Jaya's Immolating Inferno", "Legendary Sorcery", "{X}{R}{R}")
	pushHandSpell(p, "Gut Shot", "Instant", "{R/P}")
	pushHandSpell(p, "Kess, Dissident Mage", "Legendary Creature — Human Wizard", "{5}{U}{B}{R}")
	if err := castAutoTapped(g, p, "{2}"); err != nil {
		t.Fatalf("auto-tapped {2}: %v", err)
	}
	tapped := tappedNames(g, p.ID)
	for _, id := range red {
		if tapped[id] {
			t.Errorf("%s tapped for {2}; Drowned Catacomb and Fetid Pools pay it and keep three red sources", g.sourceNameLocked(id))
		}
	}
	if n := len(tapped); n != 2 {
		t.Errorf("%d lands tapped for {2}, want 2", n)
	}
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("%d mana floating, want none", n)
	}
}

// The guard: with only the commander held, which needs one of each colour,
// any two lands keep it payable, and the payment still leaves a source of
// every colour it prints.
func TestAutoTapGenericCostBesideAHeldCommanderAlone(t *testing.T) {
	g, p := tap43Table(t)
	tap43Board(g, p)
	pushHandSpell(p, "Kess, Dissident Mage", "Legendary Creature — Human Wizard", "{5}{U}{B}{R}")
	if err := castAutoTapped(g, p, "{2}"); err != nil {
		t.Fatalf("auto-tapped {2}: %v", err)
	}
	tapped := tappedNames(g, p.ID)
	if n := len(tapped); n != 2 {
		t.Errorf("%d lands tapped for {2}, want 2", n)
	}
	var made [5]bool
	for _, c := range g.Battlefield.Cards {
		if c.Controller != p.ID || c.Tapped {
			continue
		}
		for _, m := range g.ProducibleManaLocked(c) {
			if k := indexOfColor(m); k >= 0 {
				made[k] = true
			}
		}
	}
	for k, col := range []string{"U", "B", "R"} {
		if !made[[]int{1, 2, 3}[k]] {
			t.Errorf("no untapped source of {%s} left for the commander", col)
		}
	}
}

func indexOfColor(m string) int {
	for k, c := range []string{"W", "U", "B", "R", "G"} {
		if m == c {
			return k
		}
	}
	return -1
}
