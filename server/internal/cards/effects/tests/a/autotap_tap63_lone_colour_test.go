package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_tap63_lone_colour_test.go — tap63 (#8560). With nothing held, a
// generic was paid with the only source of a colour while a second source
// of a colour the payment leaves open paid the same: the Forest beside two
// Plains. The generic order now pays first with a source whose colours
// another unused permanent makes (genericRank.lone), below the wish, the
// thrift tiers, Keep and the hand's demand. Ordering only (#1212).

const (
	tap63LoneSignetOracle    = "0bc7f093-bef0-4f1a-852c-4b75ebf54838"
	tap63LoneMindStoneOracle = "c97361b5-af16-4a7b-af85-a429dbaf4ad2"
	tap63LoneGorgeOracle     = "e90a1381-c9c1-4f57-928c-5d19dc065274"
)

func tap63LoneBoard(t *testing.T, identity []string, names ...string) (*game.Game, *game.Player, []uuid.UUID) {
	t.Helper()
	g, me, _ := effectstest.SpendTable(t)
	effectstest.RiderGiveImportedCommander(g, me, "Probe Commander", "", identity)
	var ids []uuid.UUID
	for _, name := range names {
		switch name {
		case "Arcane Signet":
			ids = append(ids, effectstest.PushCatalogPermanent(g, me.ID, name, "Artifact", tap63LoneSignetOracle, false))
		case "Mind Stone":
			ids = append(ids, effectstest.PushCatalogPermanent(g, me.ID, name, "Artifact", tap63LoneMindStoneOracle, false))
		case "Shivan Gorge":
			ids = append(ids, effectstest.PushCatalogPermanent(g, me.ID, name, "Legendary Land", tap63LoneGorgeOracle, false))
		default:
			ids = append(ids, effectstest.PushCatalogPermanent(g, me.ID, name, "Basic Land — "+name, "", false))
		}
	}
	return g, me, ids
}

func tap63LoneCast(t *testing.T, g *game.Game, me *game.Player, cost string) {
	t.Helper()
	spell := effectstest.HandSpell(me, "Probe Sorcery", "Sorcery", cost)
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("auto-tapped cast of %s: %v", cost, err)
	}
}

func tap63LoneTapped(t *testing.T, g *game.Game, ids []uuid.UUID, names []string, name string) int {
	t.Helper()
	n := 0
	for i, id := range ids {
		if names[i] != name {
			continue
		}
		if c, ok := effectstest.AangCardOnBF(g, id); ok && c.Tapped {
			n++
		}
	}
	return n
}

// The issue's boards on legal Commander decks.
func TestTap63GenericSparesTheOnlySourceOfAColour(t *testing.T) {
	cases := []struct {
		name     string
		identity []string
		board    []string
		cost     string
		spared   string // the lone source that must stay untapped
		paidBy   string // a source of a duplicated colour that pays
	}{
		{"the Swamp beside two Mountains and two utility sources", []string{"B", "R"}, []string{"Swamp", "Mountain", "Mountain", "Mind Stone", "Shivan Gorge"}, "{1}", "Swamp", "Mountain"},
		{"the Forest beside two Plains", []string{"G", "W"}, []string{"Forest", "Plains", "Plains"}, "{1}", "Forest", "Plains"},
		{"the Island beside two Plains for {2}", []string{"U", "W"}, []string{"Island", "Plains", "Plains", "Plains"}, "{2}", "Island", "Plains"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g, me, ids := tap63LoneBoard(t, tc.identity, tc.board...)
			tap63LoneCast(t, g, me, tc.cost)
			if n := tap63LoneTapped(t, g, ids, tc.board, tc.spared); n != 0 {
				t.Errorf("%s tapped for %s: it is the only source of its colour", tc.spared, tc.cost)
			}
			if n := tap63LoneTapped(t, g, ids, tc.board, tc.paidBy); n == 0 {
				t.Errorf("no %s tapped for %s", tc.paidBy, tc.cost)
			}
		})
	}
}

// Each pick reads what the plan leaves: {2} from a Swamp, two Mountains
// and two Forests is a Mountain and a Forest, so all three colours stay.
// Read once, both Mountains would pay and the {R} would be gone.
func TestTap63GenericRereadsTheLoneColourAfterEachPick(t *testing.T) {
	names := []string{"Swamp", "Mountain", "Mountain", "Forest", "Forest"}
	g, me, ids := tap63LoneBoard(t, []string{"B", "G", "R"}, names...)
	tap63LoneCast(t, g, me, "{2}")
	for name, want := range map[string]int{"Swamp": 0, "Mountain": 1, "Forest": 1} {
		if n := tap63LoneTapped(t, g, ids, names, name); n != want {
			t.Errorf("%d %s tapped for {2}, want %d", n, name, want)
		}
	}
}

// The guard: a held card's demand still decides first. With a held
// {W}{W} the two Plains are what it needs, so the Forest pays the {1}.
func TestTap63HeldDemandStillBeatsTheLoneColour(t *testing.T) {
	names := []string{"Forest", "Plains", "Plains"}
	g, me, ids := tap63LoneBoard(t, []string{"G", "W"}, names...)
	effectstest.HandSpell(me, "Held Instant", "Instant", "{W}{W}")
	tap63LoneCast(t, g, me, "{1}")
	if n := tap63LoneTapped(t, g, ids, names, "Forest"); n != 1 {
		t.Errorf("Forest tapped %d, want 1: the held {W}{W} needs both Plains", n)
	}
}
