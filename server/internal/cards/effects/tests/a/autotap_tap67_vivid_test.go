package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_tap67_vivid_test.go — tap67 (#8575). A Vivid land has a free
// row for its own colour and a charge-counter row for any colour. Where a
// basic pays the same pip, tapping the Vivid land's free row spends the
// any-colour row with it: the Forest left untapped makes only {G}, the
// Grove left untapped makes any colour. Among candidates equal on every
// other key, the row whose permanent has a wider row comes after the one
// that makes only what it pays. Ordering only (#1212).

const (
	tap67PassageOracle = "f29dc596-2121-4421-8463-15f6c2e8b9b3"
	tap67TreetopOracle = "b53f216d-1592-4eee-b204-502a805fbc8c"
)

// tap67Board seats a commander of `identity` and puts `names` on seat 0's
// battlefield in order; a Vivid Grove gets `charges` charge counters.
func tap67Board(t *testing.T, identity []string, charges int, names ...string) (*game.Game, *game.Player, []uuid.UUID) {
	t.Helper()
	g, me, _ := effectstest.SpendTable(t)
	effectstest.RiderGiveImportedCommander(g, me, "Probe Commander", "", identity)
	var ids []uuid.UUID
	for _, name := range names {
		var id uuid.UUID
		switch name {
		case "Vivid Grove":
			id = effectstest.PushCatalogPermanent(g, me.ID, name, "Land", effectstest.VividGroveOracle, false)
			if charges > 0 {
				effectstest.AddCountersForTest(g, id, game.CounterCharge, charges)
			}
		case "Rogue's Passage":
			id = effectstest.PushCatalogPermanent(g, me.ID, name, "Land", tap67PassageOracle, false)
		case "Treetop Village":
			id = effectstest.PushCatalogPermanent(g, me.ID, name, "Land", tap67TreetopOracle, false)
		case "Kessig Wolf Run":
			id = effectstest.PushCatalogPermanent(g, me.ID, name, "Land", effectstest.KessigWolfRunOracle, false)
		default:
			id = effectstest.PushCatalogPermanent(g, me.ID, name, "Basic Land — "+name, "", false)
		}
		ids = append(ids, id)
	}
	g.BumpLayerVersionForTest()
	return g, me, ids
}

func TestTap67VividGroveStaysForItsAnyColourRow(t *testing.T) {
	cases := []struct {
		name     string
		identity []string
		board    []string
		cost     string
		tapped   []bool
	}{
		{"GRW {G}", []string{"G", "R", "W"},
			[]string{"Rogue's Passage", "Vivid Grove", "Plains", "Forest"}, "{G}",
			[]bool{false, false, false, true}},
		{"BG {1}{G}", []string{"B", "G"},
			[]string{"Swamp", "Vivid Grove", "Forest"}, "{1}{G}",
			[]bool{true, false, true}},
		{"GR {1}{G}{R}", []string{"G", "R"},
			[]string{"Vivid Grove", "Forest", "Mountain", "Treetop Village"}, "{1}{G}{R}",
			[]bool{false, true, true, true}},
		{"BGR {3}{G}", []string{"B", "G", "R"},
			[]string{"Vivid Grove", "Treetop Village", "Forest", "Forest", "Swamp", "Kessig Wolf Run"}, "{3}{G}",
			// The issue's probe named Swamp over Kessig Wolf Run; the two
			// lands left can't fund the Wolf Run's {2}{R}{G} (tap63), so its
			// {C} pays first (#2278) and the Swamp's {B} stays with the Grove.
			[]bool{false, true, true, true, false, true}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g, me, ids := tap67Board(t, tc.identity, 2, tc.board...)
			tap63Cast(t, g, me, tc.cost)
			for i, name := range tc.board {
				assertTapped(t, g, ids[i], tc.tapped[i], name)
			}
			for i, name := range tc.board {
				if name == "Vivid Grove" {
					if n := effectstest.AangCounterCount(g, ids[i], game.CounterCharge); n != 2 {
						t.Errorf("Vivid Grove has %d charge counters, want 2", n)
					}
				}
			}
		})
	}
}

// Guards. With no counter, the Grove's any-colour row can't be paid and
// the Grove is a plain {G} source: either it or the Forest pays, one tap.
// Alone, the Grove pays {G} with its free row and keeps its counters.
func TestTap67VividGroveWithoutCountersIsAPlainSource(t *testing.T) {
	g, me, ids := tap67Board(t, []string{"G", "U"}, 0, "Vivid Grove", "Forest")
	tap63Cast(t, g, me, "{G}")
	n := 0
	for _, id := range ids {
		if c, ok := effectstest.AangCardOnBF(g, id); ok && c.Tapped {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("%d permanents tapped for {G}, want 1", n)
	}
}

func TestTap67VividGroveAlonePaysWithItsFreeRow(t *testing.T) {
	g, me, ids := tap67Board(t, []string{"G", "U"}, 2, "Vivid Grove", "Island")
	tap63Cast(t, g, me, "{G}")
	assertTapped(t, g, ids[0], true, "Vivid Grove")
	assertTapped(t, g, ids[1], false, "Island")
	if n := effectstest.AangCounterCount(g, ids[0], game.CounterCharge); n != 2 {
		t.Fatalf("Vivid Grove has %d charge counters, want 2: its {G} row pays", n)
	}
}
