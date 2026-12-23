package game

import (
	"testing"
)

const (
	testTap19bForest = "test-tap19b-gifted-forest"
	testTap19bVista  = "test-tap19b-canopy-vista"
	testTap19bPlains = "test-tap19b-plains"
)

func TestTap19bGiftedForest(t *testing.T) {
	g, p := fallbackTable(t)
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testTap19bForest:
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{G}", Label: "Add {G}"},
				{TapCost: true, Produced: "{W2|U2|B2|R2|G2}", Label: "Add two mana of any one color"},
			}
		case testTap19bVista:
			return []ManaAbilityShape{{TapCost: true, Produced: "{G|W}", Label: "Add {G} or {W}"}}
		case testTap19bPlains:
			return []ManaAbilityShape{{TapCost: true, Produced: "{W}", Label: "Add {W}"}}
		}
		return nil
	})
	forest := pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", testTap19bForest)
	vista := pushBattlefieldForTest(g, p.ID, "Canopy Vista", "Land — Forest Plains", testTap19bVista)
	plains := pushBattlefieldForTest(g, p.ID, "Plains", "Basic Land — Plains", testTap19bPlains)
	pushTreasures(g, p, 2)
	pushHandSpell(p, "Lotus Cobra", "Creature", "{1}{G}")
	pushHandSpell(p, "Abuelo's Awakening", "Sorcery", "{X}{3}{W}")
	if err := castAutoTapped(g, p, "{2}{G}"); err != nil {
		t.Fatal(err)
	}
	t.Logf("forest=%v vista=%v plains=%v pool=%d", tappedForTest(g, forest), tappedForTest(g, vista), tappedForTest(g, plains), p.ManaPool.Total())
}
