package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tapaudit18_rider_test.go — tapaudit18, #7424. A costed plan
// that names a rider land's mana to fund a filter. The executor's funding
// walk (payPlannedManaCostLocked) passed over a named token that carries
// a spend rider and paid the filter's {1} from the pool as a whole, which
// spent other mana than the plan meant: Faceless Haven's {S}{S}{S} funded
// Arcum's Astrolabe from Path of Ancestry's {W} (scry rider), the walk
// spent the Haven's snow {C}, Path's {W} was left for an {S}, and the
// activation the move list offered was refused (seed 104500).

const (
	testTA18RHaven = "test-tapaudit18-faceless-haven"
	testTA18RSink  = "test-tapaudit18-snowfield-sinkhole"
	testTA18RPath  = "test-tapaudit18-path-of-ancestry"
	testTA18RAstro = "test-tapaudit18r-arcums-astrolabe"
)

func tapaudit18RiderBoard(t *testing.T, rider bool) (*Game, *Player, map[string]uuid.UUID) {
	t.Helper()
	g, p := fallbackTable(t)
	path := ManaAbilityShape{TapCost: true, Produced: "{W|B}", Label: "Add {W} or {B}"}
	if rider {
		path.SpendRiders = []ManaSpendRider{hasteForCreatures()}
	}
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testTA18RHaven:
			return []ManaAbilityShape{{TapCost: true, Produced: "{C}", Label: "Add {C}"}}
		case testTA18RSink:
			return []ManaAbilityShape{{TapCost: true, Produced: "{W|B}", Label: "Add {W} or {B}"}}
		case testTA18RPath:
			return []ManaAbilityShape{path}
		case testTA18RAstro:
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{W|U|B|R|G}", Label: "{1}, {T}: Add one mana of any color"}}
		}
		return nil
	})
	ids := map[string]uuid.UUID{
		"Faceless Haven":     pushBattlefieldForTest(g, p.ID, "Faceless Haven", "Snow Land", testTA18RHaven),
		"Path of Ancestry":   pushBattlefieldForTest(g, p.ID, "Path of Ancestry", "Land", testTA18RPath),
		"Arcum's Astrolabe":  pushBattlefieldForTest(g, p.ID, "Arcum's Astrolabe", "Snow Artifact", testTA18RAstro),
		"Snowfield Sinkhole": pushBattlefieldForTest(g, p.ID, "Snowfield Sinkhole", "Snow Land — Plains Swamp", testTA18RSink),
	}
	return g, p, ids
}

// #7424, seed 104500: three snow mana from the Haven, the Sinkhole and
// the Astrolabe, whose {1} only Path's {W} can pay. The move list's probe
// and the payment now agree.
func TestAutoTapFundsAFilterWithARiderLandsMana(t *testing.T) {
	g, p, ids := tapaudit18RiderBoard(t, true)
	if !topUpPays(g, p.ID, costFor(t, "{S}{S}{S}")) {
		t.Fatal("planner: Path funding the Astrolabe should pay {S}{S}{S}")
	}
	if err := castAutoTapped(g, p, "{S}{S}{S}"); err != nil {
		t.Fatalf("auto-tapped {S}{S}{S}: %v", err)
	}
	for name, id := range ids {
		if !tappedForTest(g, id) {
			t.Errorf("%s was not tapped", name)
		}
	}
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("%d mana floating, want none: %v", n, p.ManaPool)
	}
}

// Guard: the same board with no rider on Path paid before the fix and
// still does.
func TestAutoTapFundsAFilterWithAPlainLandsMana(t *testing.T) {
	g, p, _ := tapaudit18RiderBoard(t, false)
	if err := castAutoTapped(g, p, "{S}{S}{S}"); err != nil {
		t.Fatalf("auto-tapped {S}{S}{S}: %v", err)
	}
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("%d mana floating, want none: %v", n, p.ManaPool)
	}
}
