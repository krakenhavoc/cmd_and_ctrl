package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tap20_test.go — #7370 (tap19): a land tapped for less than it
// makes beside untapped Treasures. fullerPlanLocked's neighbour try
// (tapaudit7, #7029) leaves one planned neighbour out; with Treasures on
// the board the greedy recruit cracked one for the mana still owed before
// it tried the enchanted land's fuller ability, and heldThrift drops a
// plan that spends a Treasure, so the neighbour stayed tapped.

const (
	testTap20GiftForest = "test-tap20-gift-of-paradise-forest"
	testTap20Vista      = "test-tap20-canopy-vista"
)

func tap20Table(t *testing.T) (*Game, *Player) {
	t.Helper()
	g, p := fallbackTable(t)
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testTap20GiftForest:
			// A Forest enchanted with Gift of Paradise: its own {G}, and
			// the Aura's "{T}: Add two mana of any one color."
			return []ManaAbilityShape{
				{TapCost: true, Produced: "{G}", Label: "Add {G}"},
				{TapCost: true, Produced: "{W2|U2|B2|R2|G2}", Label: "Add two mana of any one color"},
			}
		case testTap20Vista:
			return []ManaAbilityShape{{TapCost: true, Produced: "{G|W}", Label: "Add {G} or {W}"}}
		case "zz-plains":
			return []ManaAbilityShape{{TapCost: true, Produced: "{W}", Label: "Add {W}"}}
		}
		return nil
	})
	return g, p
}

func tap20Board(t *testing.T, treasures int) (*Game, *Player, uuid.UUID, uuid.UUID, uuid.UUID, []uuid.UUID) {
	t.Helper()
	g, p := tap20Table(t)
	forest := pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", testTap20GiftForest)
	vista := pushBattlefieldForTest(g, p.ID, "Canopy Vista", "Land — Forest Plains", testTap20Vista)
	plains := pushBattlefieldForTest(g, p.ID, "Plains", "Basic Land — Plains", "zz-plains")
	tr := pushTreasures(g, p, treasures)
	pushHandSpell(p, "Lotus Cobra", "Creature — Snake", "{1}{G}")
	pushHandSpell(p, "Abuelo's Awakening", "Sorcery", "{X}{3}{W}")
	return g, p, forest, vista, plains, tr
}

// David and Carol Marcus, Creators {2}{G} (seed 93101, round 6, the
// ta19k-10-wbg seat): the Forest's two and one other land pay, and no
// Treasure is cracked. Develop tapped all three lands. Which land stays
// (Canopy Vista rather than the Plains) is the held judge's colour
// tie-break (follow4, coloursLeftAfter): TestAutoTapLeavesCanopyVistaBesideAGiftOfParadiseForest.
func TestAutoTapPaysWithAGiftOfParadiseForestsTwoBesideTreasures(t *testing.T) {
	g, p, forest, vista, plains, tr := tap20Board(t, 2)

	if err := castAutoTapped(g, p, "{2}{G}"); err != nil {
		t.Fatalf("auto-tapped {2}{G}: %v", err)
	}
	if !tappedForTest(g, forest) {
		t.Error("the enchanted Forest was left untapped")
	}
	if tappedForTest(g, vista) && tappedForTest(g, plains) {
		t.Error("Canopy Vista and the Plains were both tapped; the Forest's two and one of them pay")
	}
	for _, id := range tr {
		if !onBattlefieldForTest(g, id) {
			t.Error("a Treasure was sacrificed")
		}
	}
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("pool = %v, want nothing floating", p.ManaPool)
	}
}

// The same board without Treasures already paid that way: the guard.
func TestAutoTapPaysWithAGiftOfParadiseForestsTwoWithoutTreasures(t *testing.T) {
	g, p, _, vista, plains, _ := tap20Board(t, 0)

	if err := castAutoTapped(g, p, "{2}{G}"); err != nil {
		t.Fatalf("auto-tapped {2}{G}: %v", err)
	}
	if tappedForTest(g, vista) && tappedForTest(g, plains) {
		t.Error("Canopy Vista and the Plains were both tapped; the Forest's two and one of them pay")
	}
}

// Where the lands can't pay alone ({5}{G}: four from the lands), the
// Treasures are still cracked.
func TestAutoTapStillCracksTreasuresBesideAGiftOfParadiseForestWhenNeeded(t *testing.T) {
	g, p, _, _, _, tr := tap20Board(t, 2)

	if err := castAutoTapped(g, p, "{5}{G}"); err != nil {
		t.Fatalf("auto-tapped {5}{G}: %v", err)
	}
	for _, id := range tr {
		if onBattlefieldForTest(g, id) {
			t.Error("a Treasure stayed; the lands make four of the six")
		}
	}
}

// tap20-2: of the two plans that pay with the Forest's two, the one that
// leaves Canopy Vista ({G} or {W}) untapped beats the one that leaves the
// Plains ({W}): both leave one mana, and the Vista makes more colours
// (follow4's tie-break, coloursLeftAfter).
func TestAutoTapLeavesCanopyVistaBesideAGiftOfParadiseForest(t *testing.T) {
	for _, n := range []int{0, 2} {
		g, p, forest, vista, plains, _ := tap20Board(t, n)

		if err := castAutoTapped(g, p, "{2}{G}"); err != nil {
			t.Fatalf("%d Treasures: auto-tapped {2}{G}: %v", n, err)
		}
		if !tappedForTest(g, forest) || !tappedForTest(g, plains) || tappedForTest(g, vista) {
			t.Errorf("%d Treasures: want the Forest's two and the Plains, Canopy Vista untapped", n)
		}
	}
}
