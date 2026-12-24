package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_held_trim_test.go — #7320 (tapaudit14). Gaea's Cradle with six
// creatures out pays {3}{G} alone, yet the auto-tapper tapped a Forest
// for the {G} beside it and floated three mana. The held-card climb
// leaves one permanent (and its same-name twins) out at a time and lets
// the planner split the cost afresh: with the Forests left out it pays
// the {G} with Woodland Cemetery, which strands a held {B} card, so the
// plan that taps the Cradle alone was never reached (Giant Spider, seed
// 81400 r12).

// pushTA14Cradle is Gaea's Cradle with six creatures out: {T}: add six
// {G}. The fixed count stands in for the catalog's per-creature amount.
func pushTA14Cradle(g *Game, p *Player) uuid.UUID {
	return pushPlannerSource(g, p, "Gaea's Cradle", "Legendary Land", "", tapAbility("{G}{G}{G}{G}{G}{G}"))
}

func TestAutoTapPaysWithGaeasCradleAloneBesideAHeldBlackCard(t *testing.T) {
	g, p := fallbackTable(t)
	cemetery := pushPlannerSource(g, p, "Woodland Cemetery", "Land", "", tapAbility("{B|G}"))
	cradle := pushTA14Cradle(g, p)
	f1 := pushPlannerSource(g, p, "Forest", "Basic Land — Forest", "", tapAbility("{G}"))
	f2 := pushPlannerSource(g, p, "Forest", "Basic Land — Forest", "", tapAbility("{G}"))
	pushTypedCardToHandWithCost(p, "Biotransference", "Enchantment", "{2}{B}{B}")

	if err := castAutoTapped(g, p, "{3}{G}"); err != nil {
		t.Fatalf("auto-tapped {3}{G}: %v", err)
	}
	keepCostedTapped(t, g, map[string]uuid.UUID{"Gaea's Cradle": cradle},
		map[string]uuid.UUID{"Woodland Cemetery": cemetery, "first Forest": f1, "second Forest": f2})
	if n := p.ManaPool.Total(); n != 2 {
		t.Errorf("%d mana floating, want the Cradle's 2 spare: %v", n, p.ManaPool)
	}
}

// The trim is bounded by the plan it trims, not by the first plan: the
// first plan fired a land's rider, a held {R} card then took that land
// back (#6954), and the Forest tapped in its place is still not needed
// beside the Cradle.
func TestAutoTapTrimsAPlanThatGaveUpARider(t *testing.T) {
	g, p := fallbackTable(t)
	rider := pushPlannerSource(g, p, "Rider Land", "Land", "",
		ManaAbilityShape{TapCost: true, Produced: "{G|R}", SpendRiders: []ManaSpendRider{hasteForCreatures()}})
	cemetery := pushPlannerSource(g, p, "Woodland Cemetery", "Land", "", tapAbility("{B|G}"))
	cradle := pushTA14Cradle(g, p)
	forest := pushPlannerSource(g, p, "Forest", "Basic Land — Forest", "", tapAbility("{G}"))
	pushTypedCardToHandWithCost(p, "Held Red", "Enchantment", "{R}")
	pushTypedCardToHandWithCost(p, "Held Black", "Enchantment", "{1}{B}")
	spider := pushTypedCardToHandWithCost(p, "Giant Spider", "Creature — Spider", "{3}{G}")

	castHeld(t, g, p, spider)
	keepCostedTapped(t, g, map[string]uuid.UUID{"Gaea's Cradle": cradle},
		map[string]uuid.UUID{"Rider Land": rider, "Woodland Cemetery": cemetery, "Forest": forest})
}

// Guard: a source that makes only colourless mana cannot pay the {G},
// so one Forest is still tapped beside it (and only one).
func TestAutoTapStillTapsAForestBesideAColourlessBigLand(t *testing.T) {
	g, p := fallbackTable(t)
	big := pushPlannerSource(g, p, "Big Land", "Land", "", tapAbility("{C}{C}{C}"))
	pushPlannerSource(g, p, "Forest", "Basic Land — Forest", "", tapAbility("{G}"))
	pushTypedCardToHandWithCost(p, "Giant Spider", "Creature", "{3}{G}")

	if err := castAutoTapped(g, p, "{2}{G}"); err != nil {
		t.Fatalf("auto-tapped {2}{G}: %v", err)
	}
	keepCostedTapped(t, g, map[string]uuid.UUID{"Big Land": big}, nil)
	forests := 0
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Forest" && c.Tapped {
			forests++
		}
	}
	if forests != 1 {
		t.Errorf("%d Forests tapped, want 1 for the {G}", forests)
	}
}

// tap24's board on #7320 (seed 7620402 r19): a creature that makes one
// mana of each of three colours pays {1}{W}{U} alone, with no Island
// tapped beside it.
func TestAutoTapPaysWithAThreeColourCreatureAlone(t *testing.T) {
	g, p := fallbackTable(t)
	elder := pushPlannerSource(g, p, "Faeburrow Elder", "Creature — Treefolk Druid", "", tapAbility("{G}{W}{U}"))
	island := pushPlannerSource(g, p, "Island", "Basic Land — Island", "", tapAbility("{U}"))

	if err := castAutoTapped(g, p, "{1}{W}{U}"); err != nil {
		t.Fatalf("auto-tapped {1}{W}{U}: %v", err)
	}
	keepCostedTapped(t, g, map[string]uuid.UUID{"Faeburrow Elder": elder}, map[string]uuid.UUID{"Island": island})
}
