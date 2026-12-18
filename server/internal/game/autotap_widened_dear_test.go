package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_widened_dear_test.go — #6993. A symbol a spend grant widened
// (ColorRequirement.AnyMana, "spend mana as though it were mana of any
// type") is paid by its printed colour first (#1928), but only among
// sources that cost nothing beyond a tap. A Treasure or a painland that
// makes the printed colour is spent for it only when no cheap source
// pays the symbol at all: a Swamp pays a widened {W} for nothing, and
// the Treasure stays.

const testWidenedPainland = "test-widened-dear-painland"

func widenedDearTable(t *testing.T) (*Game, *Player) {
	t.Helper()
	g, me, _ := spendGrantTable(t)
	pushSpendGrant(g, me, anyColorYouOracle)
	return g, me
}

func castWidened(t *testing.T, g *Game, me *Player, cost string) {
	t.Helper()
	spell := pushHandSpell(me, "Widened Spell", "Sorcery", cost)
	if err := g.CastSpell(me.ID, spell, CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("auto-tapped %s: %v", cost, err)
	}
}

func tappedOrGone(g *Game, id uuid.UUID) (tapped, gone bool) {
	c := findBattlefieldCard(g, id)
	if c == nil {
		return false, true
	}
	return c.Tapped, false
}

// The headline (seed 36411, Fumigate cast from exile): a widened {W}
// with a Treasure and a Swamp untapped taps the Swamp.
func TestAutoTapPaysAWidenedSymbolWithALandBeforeATreasure(t *testing.T) {
	g, me := widenedDearTable(t)
	swamp := pushBattlefieldForTest(g, me.ID, "Swamp", "Basic Land — Swamp", "")
	treasure := pushTreasures(g, me, 1)[0]

	castWidened(t, g, me, "{W}")
	if _, gone := tappedOrGone(g, treasure); gone {
		t.Error("the Treasure was cracked for a widened {W} the Swamp pays")
	}
	if tapped, _ := tappedOrGone(g, swamp); !tapped {
		t.Error("the Swamp was not tapped")
	}
}

// Seed 36407 (Sunbird's Invocation {5}{R}): generic beside the widened
// symbol, and the lands cover all of it.
func TestAutoTapPaysAWidenedSymbolAndGenericWithLandsBeforeATreasure(t *testing.T) {
	g, me := widenedDearTable(t)
	pushUntappedLands(t, g, me, 2, "Basic Land — Island")
	pushUntappedLands(t, g, me, 1, "Basic Land — Swamp")
	treasure := pushTreasures(g, me, 1)[0]

	castWidened(t, g, me, "{2}{R}")
	if _, gone := tappedOrGone(g, treasure); gone {
		t.Error("the Treasure was cracked for a widened {R} the lands pay")
	}
}

// A painland's coloured half costs life; its {C} and a Swamp pay the
// widened {R}{R} for nothing.
func TestAutoTapPaysAWidenedSymbolWithALandBeforeAPainlandsColor(t *testing.T) {
	g, me := widenedDearTable(t)
	rider := func(*Game, uuid.UUID, uuid.UUID) error { return nil }
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		if oracleID == testWidenedPainland {
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{C}", Label: "Add {C}"},
				{TapCost: true, Produced: "{R|W}", Label: "Add {R} or {W}. 1 damage to you", Rider: rider, RiderSelfDamage: 1},
			}
		}
		return nil
	})
	pushBattlefieldForTest(g, me.ID, "Battlefield Forge", "Land", testWidenedPainland)
	pushBattlefieldForTest(g, me.ID, "Swamp", "Basic Land — Swamp", "")
	me.Life = 20

	castWidened(t, g, me, "{R}{R}")
	if me.Life != 20 {
		t.Errorf("life = %d, want 20: the Swamp and the painland's {C} pay the widened {R}{R}", me.Life)
	}
}

// Guards. The printed colour still comes first among cheap sources, so a
// spell that reads the colours spent keeps its mode: a Plains beside a
// Swamp and a Treasure pays the {W}.
func TestAutoTapStillPaysAWidenedSymbolsPrintedColorFromACheapSource(t *testing.T) {
	g, me := widenedDearTable(t)
	plains := pushBattlefieldForTest(g, me.ID, "Plains", "Basic Land — Plains", "")
	swamp := pushBattlefieldForTest(g, me.ID, "Swamp", "Basic Land — Swamp", "")
	treasure := pushTreasures(g, me, 1)[0]

	castWidened(t, g, me, "{W}")
	if tapped, _ := tappedOrGone(g, plains); !tapped {
		t.Error("the Plains was not tapped for the printed {W}")
	}
	if tapped, _ := tappedOrGone(g, swamp); tapped {
		t.Error("the Swamp was tapped where the Plains makes the printed {W}")
	}
	if _, gone := tappedOrGone(g, treasure); gone {
		t.Error("the Treasure was cracked")
	}
}

// ...and the Treasure still pays when nothing cheap is left.
func TestAutoTapStillCracksATreasureForAWidenedSymbolNothingElsePays(t *testing.T) {
	g, me := widenedDearTable(t)
	pushBattlefieldForTest(g, me.ID, "Swamp", "Basic Land — Swamp", "")
	treasure := pushTreasures(g, me, 1)[0]

	castWidened(t, g, me, "{W}{W}")
	if _, gone := tappedOrGone(g, treasure); !gone {
		t.Error("the Treasure was not cracked for the second {W}")
	}
}
