package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tapaudit18_test.go — tapaudit18, #7423. A frozen source (Mana
// Vault: the untap step will not untap it, #1242) that the payment must
// tap anyway, beside a costed filter its spare mana could fund. The
// costed planner books every plain source before a frozen one, so its
// plan tapped the lands too, and the one-out retries of #6931's
// unstrandCostedLocked still tapped one of them: Frost Raptor {2}{U} was
// paid with Mana Vault and a Snow-Covered Island, floating a {C}, beside
// an untapped Arcum's Astrolabe (seed 103306 r3).

const (
	testTA18Vault  = "test-tapaudit18-mana-vault"
	testTA18Astro  = "test-tapaudit18-arcums-astrolabe"
	testTA18Island = "test-tapaudit18-island"
	testTA18Forest = "test-tapaudit18-forest"
)

func tapaudit18Table(t *testing.T, frozen bool) (*Game, *Player) {
	t.Helper()
	g, p := fallbackTable(t)
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testTA18Vault:
			return []ManaAbilityShape{{TapCost: true, Produced: "{C}{C}{C}", Label: "Add {C}{C}{C}"}}
		case testTA18Astro:
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{W|U|B|R|G}", Label: "{1}, {T}: Add one mana of any color"}}
		}
		return nil
	})
	if frozen {
		// "Mana Vault doesn't untap during your untap step."
		withCatalogUntapStepRestrictions(t, func(key string) []UntapStepRestriction {
			if key != testTA18Vault {
				return nil
			}
			return []UntapStepRestriction{{Restricts: func(target *Card, _ *Game, source *Card) bool { return target.InstanceID == source.InstanceID }}}
		})
	}
	return g, p
}

func tapaudit18Board(g *Game, p *Player) map[string]uuid.UUID {
	return map[string]uuid.UUID{
		"Mana Vault":        pushBattlefieldForTest(g, p.ID, "Mana Vault", "Artifact", testTA18Vault),
		"Arcum's Astrolabe": pushBattlefieldForTest(g, p.ID, "Arcum's Astrolabe", "Snow Artifact", testTA18Astro),
		"Island":            pushBattlefieldForTest(g, p.ID, "Snow-Covered Island", "Basic Snow Land — Island", testTA18Island),
		"Forest":            pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", testTA18Forest),
	}
}

// #7423, seed 103306 r3: three lands' worth of {2}{U} is more than the
// Island, the Forest and the Astrolabe make, so the frozen Vault is
// tapped either way. Its spare {C} funds the Astrolabe, whose {U} pays
// with the Vault's other two: both lands stay untapped and nothing
// floats.
func TestAutoTapFundsArcumsAstrolabeFromAFrozenManaVaultsSpare(t *testing.T) {
	g, p := tapaudit18Table(t, true)
	ids := tapaudit18Board(g, p)
	if err := castAutoTapped(g, p, "{2}{U}"); err != nil {
		t.Fatalf("auto-tapped {2}{U}: %v", err)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Mana Vault": ids["Mana Vault"], "Arcum's Astrolabe": ids["Arcum's Astrolabe"]},
		map[string]uuid.UUID{"Island": ids["Island"], "Forest": ids["Forest"]})
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("%d mana floating, want none: %v", n, p.ManaPool)
	}
}

// The same board with a Vault that untaps: the planner already funded
// the Astrolabe from it before the fix, and still does.
func TestAutoTapFundsArcumsAstrolabeFromAnUntappingRock(t *testing.T) {
	g, p := tapaudit18Table(t, false)
	ids := tapaudit18Board(g, p)
	if err := castAutoTapped(g, p, "{2}{U}"); err != nil {
		t.Fatalf("auto-tapped {2}{U}: %v", err)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Mana Vault": ids["Mana Vault"], "Arcum's Astrolabe": ids["Arcum's Astrolabe"]},
		map[string]uuid.UUID{"Island": ids["Island"], "Forest": ids["Forest"]})
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("%d mana floating, want none: %v", n, p.ManaPool)
	}
}

// Guard: when the lands pay alone the frozen Vault is not conceded, so
// it stays untapped ({1}{U}: the Island and the Forest).
func TestAutoTapLeavesAFrozenManaVaultWhenTheLandsPay(t *testing.T) {
	g, p := tapaudit18Table(t, true)
	ids := tapaudit18Board(g, p)
	if err := castAutoTapped(g, p, "{1}{U}"); err != nil {
		t.Fatalf("auto-tapped {1}{U}: %v", err)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Island": ids["Island"], "Forest": ids["Forest"]},
		map[string]uuid.UUID{"Mana Vault": ids["Mana Vault"], "Arcum's Astrolabe": ids["Arcum's Astrolabe"]})
}
