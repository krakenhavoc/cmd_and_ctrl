package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tap21_colour_test.go — tap21's audit (seed 7520705, round 6):
// a costed source whose cost prints a colour is counted as funded by any
// mana the payment leaves, so the payment spends the one source of that
// colour.

const (
	testTap21Island  = "test-tap21-island"
	testTap21Swamp   = "test-tap21-swamp"
	testTap21Mount   = "test-tap21-mountain"
	testTap21Cairns  = "test-tap21-graven-cairns"
	testTap21Dimir   = "test-tap21-dimir-signet"
	testTap21Wizard  = "test-tap21-apprentice-wizard"
	testTap21Plains  = "test-tap21-plains"
	testTap21Thicket = "test-tap21-fire-lit-thicket"
	testTap21Forest  = "test-tap21-forest"
)

func tap21Table(t *testing.T) (*Game, *Player) {
	t.Helper()
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testTap21Island:
			return []ManaAbilityShape{{TapCost: true, Produced: "{U}", Label: "Add {U}"}}
		case testTap21Swamp:
			return []ManaAbilityShape{{TapCost: true, Produced: "{B}", Label: "Add {B}"}}
		case testTap21Mount:
			return []ManaAbilityShape{{TapCost: true, Produced: "{R}", Label: "Add {R}"}}
		case testTap21Plains:
			return []ManaAbilityShape{{TapCost: true, Produced: "{W}", Label: "Add {W}"}}
		case testTap21Forest:
			return []ManaAbilityShape{{TapCost: true, Produced: "{G}", Label: "Add {G}"}}
		case testTap21Cairns:
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{C}", Label: "Add {C}"},
				{TapCost: true, ManaCost: "{B/R}", Produced: "{B|R}{B|R}", Label: "{B/R}, {T}: Add {B}{B}, {B}{R}, or {R}{R}"},
			}
		case testTap21Thicket:
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{C}", Label: "Add {C}"},
				{TapCost: true, ManaCost: "{R/G}", Produced: "{R|G}{R|G}", Label: "{R/G}, {T}: Add {R}{R}, {R}{G}, or {G}{G}"},
			}
		case testTap21Dimir:
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{U}{B}", Label: "{1}, {T}: Add {U}{B}"}}
		case testTap21Wizard:
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{U}", Produced: "{C}{C}{C}", Label: "{U}, {T}: Add {C}{C}{C}"}}
		}
		return nil
	})
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	p := g.Seats[0]
	p.Hand.Cards = nil
	return g, p
}

// 7520705 r6: Sarkhan the Mad {3}{B}{R} from two Islands, a Swamp, a
// Mountain, Graven Cairns, Dimir Signet and Apprentice Wizard ({U}, {T}:
// add {C}{C}{C}), with Arcane Signet {2} in hand. The engine tapped both
// Islands and left the Swamp: one mana left, and the Wizard has no {U}.
// Tapping the Swamp in an Island's place pays the same and leaves the
// Island to fund the Wizard: three mana, enough for the Arcane Signet.
func TestAutoTapLeavesAnIslandForApprenticeWizardsBluePip(t *testing.T) {
	g, p := tap21Table(t)
	a := pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testTap21Island)
	b := pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testTap21Island)
	swamp := pushBattlefieldForTest(g, p.ID, "Swamp", "Basic Land — Swamp", testTap21Swamp)
	pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", testTap21Mount)
	pushBattlefieldForTest(g, p.ID, "Graven Cairns", "Land", testTap21Cairns)
	pushBattlefieldForTest(g, p.ID, "Dimir Signet", "Artifact", testTap21Dimir)
	wizard := pushBattlefieldForTest(g, p.ID, "Apprentice Wizard", "Creature — Human Wizard", testTap21Wizard)
	pushTypedCardToHandWithCost(p, "Arcane Signet", "Artifact", "{2}")

	if err := castAutoTapped(g, p, "{3}{B}{R}"); err != nil {
		t.Fatalf("auto-tapped {3}{B}{R}: %v", err)
	}
	if tappedForTest(g, a) && tappedForTest(g, b) {
		t.Errorf("both Islands were tapped; one should stay to fund Apprentice Wizard's {U}")
	}
	keepCostedTapped(t, g, map[string]uuid.UUID{"Swamp": swamp}, map[string]uuid.UUID{"Apprentice Wizard": wizard})
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
}

// The guard: with no Apprentice Wizard, which basic stays is free, and
// the payment still pays {3}{B}{R} with nothing floating.
func TestAutoTapPaysSarkhanWithNoWizardAsBefore(t *testing.T) {
	g, p := tap21Table(t)
	pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testTap21Island)
	pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testTap21Island)
	pushBattlefieldForTest(g, p.ID, "Swamp", "Basic Land — Swamp", testTap21Swamp)
	pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", testTap21Mount)
	pushBattlefieldForTest(g, p.ID, "Graven Cairns", "Land", testTap21Cairns)
	pushBattlefieldForTest(g, p.ID, "Dimir Signet", "Artifact", testTap21Dimir)

	if err := castAutoTapped(g, p, "{3}{B}{R}"); err != nil {
		t.Fatalf("auto-tapped {3}{B}{R}: %v", err)
	}
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
}
