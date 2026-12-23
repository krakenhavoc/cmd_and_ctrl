package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tap19_test.go — tap19, #7361. Coal Stoker {3}{R} (tap18's audit,
// seed 88705, round 12, the ta18k-14-ritual-br seat) was paid with a
// Mountain, Scorched Ruins ({C}{C}{C}{C}) and Model of Unity (one mana of
// any colour), floating two. The Mountain and Scorched Ruins pay it and
// float one, and Model of Unity stays untapped. #3604's overshoot fit in
// recruitGeneric swapped Scorched Ruins (4 > 3) for Model of Unity (1),
// then recruited Scorched Ruins anyway for the two still owed, and nothing
// took Model of Unity back out once Scorched Ruins covered it.

const (
	testTap19Vein     = "test-tap19-crystal-vein"
	testTap19Model    = "test-tap19-model-of-unity"
	testTap19Scorched = "test-tap19-scorched-ruins"
	testTap19Dwarven  = "test-tap19-dwarven-ruins"
	testTap19Mountain = "test-tap19-mountain"
)

func tap19Table(t *testing.T) (*Game, *Player) {
	t.Helper()
	g, p := fallbackTable(t)
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testTap19Vein:
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{C}", Label: "Add {C}"},
				{TapCost: true, SacrificeCost: true, Produced: "{C}{C}", Label: "{T}, Sacrifice this land: Add {C}{C}"},
			}
		case testTap19Model:
			return []ManaAbilityShape{{TapCost: true, Produced: "{W|U|B|R|G}", Label: "Add one mana of any color"}}
		case testTap19Scorched:
			return []ManaAbilityShape{{TapCost: true, Produced: "{C}{C}{C}{C}", Label: "Add {C}{C}{C}{C}"}}
		case testTap19Dwarven:
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{R}", Label: "Add {R}"},
				{TapCost: true, SacrificeCost: true, Produced: "{R}{R}", Label: "{T}, Sacrifice this land: Add {R}{R}"},
			}
		case testTap19Mountain:
			return []ManaAbilityShape{{TapCost: true, Produced: "{R}", Label: "Add {R}"}}
		}
		return nil
	})
	return g, p
}

// tap19Board is the 88705 r12 board: Crystal Vein, Model of Unity,
// Scorched Ruins, Dwarven Ruins and a Mountain untapped, Final Act
// {4}{B}{B} in hand and The Balrog of Moria {4}{B}{B}{R} in the command
// zone.
func tap19Board(g *Game, p *Player) map[string]uuid.UUID {
	ids := map[string]uuid.UUID{
		"Crystal Vein":   pushBattlefieldForTest(g, p.ID, "Crystal Vein", "Land", testTap19Vein),
		"Model of Unity": pushBattlefieldForTest(g, p.ID, "Model of Unity", "Artifact", testTap19Model),
		"Scorched Ruins": pushBattlefieldForTest(g, p.ID, "Scorched Ruins", "Land", testTap19Scorched),
		"Dwarven Ruins":  pushBattlefieldForTest(g, p.ID, "Dwarven Ruins", "Land", testTap19Dwarven),
		"Mountain":       pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", testTap19Mountain),
	}
	pushTypedCardToHandWithCost(p, "Final Act", "Sorcery", "{4}{B}{B}")
	balrog := NewCard("The Balrog of Moria", p.ID)
	balrog.TypeLine, balrog.ManaCost = "Legendary Creature — Avatar Demon", "{4}{B}{B}{R}"
	balrog.IsCommander = true
	p.Command.PushTop(balrog)
	return ids
}

// The 88705 board as filed: the Mountain and Scorched Ruins pay {3}{R},
// one {C} floats, and Model of Unity stays untapped.
func TestAutoTapLeavesModelOfUnityOutWhenScorchedRuinsCoversIt(t *testing.T) {
	g, p := tap19Table(t)
	ids := tap19Board(g, p)

	if err := castAutoTapped(g, p, "{3}{R}"); err != nil {
		t.Fatalf("auto-tapped {3}{R}: %v", err)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Mountain": ids["Mountain"], "Scorched Ruins": ids["Scorched Ruins"]},
		map[string]uuid.UUID{"Model of Unity": ids["Model of Unity"], "Crystal Vein": ids["Crystal Vein"], "Dwarven Ruins": ids["Dwarven Ruins"]})
	if n := p.ManaPool.Total(); n != 1 {
		t.Errorf("pool = %v, want one {C} floating", p.ManaPool)
	}
}

// Guard: {5}{R} needs the small source beside Scorched Ruins, so it is
// still tapped and nothing floats.
func TestAutoTapStillTapsASmallSourceScorchedRuinsDoesNotCover(t *testing.T) {
	g, p := tap19Table(t)
	ids := tap19Board(g, p)

	if err := castAutoTapped(g, p, "{5}{R}"); err != nil {
		t.Fatalf("auto-tapped {5}{R}: %v", err)
	}
	if !tappedForTest(g, ids["Scorched Ruins"]) || !tappedForTest(g, ids["Mountain"]) {
		t.Error("Scorched Ruins and the Mountain should both pay {5}{R}")
	}
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
}
