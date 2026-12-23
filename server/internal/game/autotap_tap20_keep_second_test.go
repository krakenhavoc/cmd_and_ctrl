package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tap20_keep_second_test.go — tap20's audit: #6834's Keep retry
// asks for a costed plan with no Keep source at all, so when one Keep is
// unavoidable a Signet that spares a SECOND was never tried (#7030's
// shape, for Keep sources).

const (
	testTap20bPlains   = "test-tap20b-plains"
	testTap20bOrzhov   = "test-tap20b-orzhov-signet"
	testTap20bHollow   = "test-tap20b-howltooth-hollow"
	testTap20bLeech    = "test-tap20b-leechridden-swamp"
	testTap20bForest   = "test-tap20b-forest"
	testTap20bSimic    = "test-tap20b-simic-signet"
	testTap20bLair     = "test-tap20b-lair-of-the-hydra"
	testTap20bPixie    = "test-tap20b-maraleaf-pixie"
	testTap20bSwampTwo = "test-tap20b-swamp"
	testTap20bTomb     = "test-tap20b-ancient-tomb"
)

func tap20bTable(t *testing.T) (*Game, *Player) {
	t.Helper()
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testTap20bPlains:
			return []ManaAbilityShape{{TapCost: true, Produced: "{W}", Label: "Add {W}"}}
		case testTap20bForest:
			return []ManaAbilityShape{{TapCost: true, Produced: "{G}", Label: "Add {G}"}}
		case testTap20bSwampTwo, testTap20bHollow, testTap20bLeech:
			return []ManaAbilityShape{{TapCost: true, Produced: "{B}", Label: "Add {B}"}}
		case testTap20bLair:
			return []ManaAbilityShape{{TapCost: true, Produced: "{G}", Label: "Add {G}"}}
		case testTap20bPixie:
			return []ManaAbilityShape{{TapCost: true, Produced: "{G|U}", Label: "Add {G} or {U}"}}
		case testTap20bTomb:
			return []ManaAbilityShape{{TapCost: true, Produced: "{C}{C}", Label: "Add {C}{C}. 2 damage to you", RiderSelfDamage: 2,
				Rider: func(*Game, uuid.UUID, uuid.UUID) error { return nil }}}
		case testTap20bOrzhov:
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{W}{B}", Label: "{1}, {T}: Add {W}{B}"}}
		case testTap20bSimic:
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{G}{U}", Label: "{1}, {T}: Add {G}{U}"}}
		}
		return nil
	})
	utility := ActivatedAbilityShape{
		Label:  "{4}{B}: Each player discards a card.",
		Cost:   AbilityCost{},
		Effect: func(*Game, *StackItem) error { return nil },
	}
	stubActivatedFor(t, testTap20bHollow, utility)
	stubActivatedFor(t, testTap20bLeech, utility)
	stubActivatedFor(t, testTap20bLair, utility)
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	p := g.Seats[0]
	p.Hand.Cards = nil
	return g, p
}

// Seed 113203 r11 (Squall, SeeD Mercenary): Sting, Bilbo's Sword's
// equip {3} from Howltooth Hollow, Leechridden Swamp, a Plains and Orzhov
// Signet. One utility land is unavoidable. The engine tapped both and
// funded the Signet from one of them; the Plains funds it instead and one
// utility land stays untapped, with the same mana left.
func TestAutoTapFundsASignetFromAPlainsWhereOneUtilityLandIsUnavoidable(t *testing.T) {
	g, p := tap20bTable(t)
	hollow := pushBattlefieldForTest(g, p.ID, "Howltooth Hollow", "Land", testTap20bHollow)
	plains := pushBattlefieldForTest(g, p.ID, "Plains", "Basic Land — Plains", testTap20bPlains)
	signet := pushBattlefieldForTest(g, p.ID, "Orzhov Signet", "Artifact", testTap20bOrzhov)
	leech := pushBattlefieldForTest(g, p.ID, "Leechridden Swamp", "Land — Swamp", testTap20bLeech)

	if err := castAutoTapped(g, p, "{3}"); err != nil {
		t.Fatalf("auto-tapped {3}: %v", err)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Plains": plains, "Orzhov Signet": signet},
		nil)
	if tappedForTest(g, hollow) && tappedForTest(g, leech) {
		t.Errorf("both utility lands tapped; one should stay untapped")
	}
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
}

// Seed 113103 r10 (Roalesk, Apex Hybrid): Asceticism's {1}{G} from Lair
// of the Hydra, Maraleaf Pixie, Ancient Tomb and Simic Signet. One Keep
// source is unavoidable (Ancient Tomb's {C}{C} costs life), so #6834's
// retry found no plan and both the Lair and the Pixie were tapped. The
// Lair funds the Signet instead, and the Pixie stays untapped to attack
// or block (a creature is kept before a utility land, #6690).
func TestAutoTapFundsASignetFromAUtilityLandWhereOneKeepIsUnavoidable(t *testing.T) {
	g, p := tap20bTable(t)
	lair := pushBattlefieldForTest(g, p.ID, "Lair of the Hydra", "Land", testTap20bLair)
	pushBattlefieldForTest(g, p.ID, "Ancient Tomb", "Land", testTap20bTomb)
	pixie := pushBattlefieldForTest(g, p.ID, "Maraleaf Pixie", "Creature — Faerie", testTap20bPixie)
	signet := pushBattlefieldForTest(g, p.ID, "Simic Signet", "Artifact", testTap20bSimic)
	life := p.Life

	if err := castAutoTapped(g, p, "{1}{G}"); err != nil {
		t.Fatalf("auto-tapped {1}{G}: %v", err)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Lair of the Hydra": lair, "Simic Signet": signet},
		map[string]uuid.UUID{"Maraleaf Pixie": pixie})
	if p.Life != life {
		t.Errorf("life %d, want %d", p.Life, life)
	}
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
}

// The guard: with a basic beside the utility land, the plain lands pay
// and the Signet stays untapped, as before.
func TestAutoTapStillPaysWithAPlainsAndASwampBesideAUtilityLand(t *testing.T) {
	g, p := tap20bTable(t)
	hollow := pushBattlefieldForTest(g, p.ID, "Howltooth Hollow", "Land", testTap20bHollow)
	plains := pushBattlefieldForTest(g, p.ID, "Plains", "Basic Land — Plains", testTap20bPlains)
	swamp := pushBattlefieldForTest(g, p.ID, "Swamp", "Basic Land — Swamp", testTap20bSwampTwo)
	signet := pushBattlefieldForTest(g, p.ID, "Orzhov Signet", "Artifact", testTap20bOrzhov)

	if err := castAutoTapped(g, p, "{2}"); err != nil {
		t.Fatalf("auto-tapped {2}: %v", err)
	}
	keepCostedTapped(t, g,
		map[string]uuid.UUID{"Plains": plains, "Swamp": swamp},
		map[string]uuid.UUID{"Howltooth Hollow": hollow, "Orzhov Signet": signet})
}
