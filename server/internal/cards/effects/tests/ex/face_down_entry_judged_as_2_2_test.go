package testsex

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// face_down_entry_judged_as_2_2_test.go: a card put onto the battlefield
// face down is turned face down before it enters (CR 708.3), and which
// entry replacements apply is decided by the permanent as it would exist
// there (CR 614.12): a 2/2 creature with no name, subtypes or colors. A
// filter that read the card underneath also told the table about it.

func entryFilterOracle(t *testing.T, name string) string {
	t.Helper()
	for s := range effects.Each() {
		if s.Name == name {
			return s.OracleID
		}
	}
	t.Fatalf("no catalog card %q", name)
	return ""
}

// hiddenCards are the kinds of card a filter could tell apart.
var hiddenCards = []struct{ name, typeLine, cost string }{
	{"Plain Bear", "Creature — Bear", "{1}{G}"},
	{"Hidden Angel", "Creature — Angel", "{3}{W}{W}"},
	{"Hidden Human", "Creature — Human", "{W}"},
	{"Hidden Artifact", "Artifact", "{2}"},
	{"Hidden Enchantment", "Enchantment", "{1}{W}"},
	{"Hidden Land", "Land", ""},
	{"Hidden Instant", "Instant", "{U}"},
}

func TestManifestedCardEntersTheSameWhateverItIs(t *testing.T) {
	for _, tc := range []struct {
		name     string
		mine     bool // the manifesting player controls it
		tapped   bool
		counters int
		exiled   bool
	}{
		{name: "Authority of the Consuls", tapped: true},
		{name: "Imposing Sovereign", tapped: true},
		{name: "Thalia, Heretic Cathar", tapped: true},
		{name: "Kismet", tapped: true},
		{name: "Root Maze"},
		{name: "Archon of Emeria"},
		{name: "Containment Priest", exiled: true},
		{name: "Giada, Font of Hope", mine: true},
		{name: "Metallic Mimic", mine: true},
		{name: "Grumgully, the Generous", mine: true, counters: 1},
	} {
		for _, hidden := range hiddenCards {
			t.Run(tc.name+"/"+hidden.name, func(t *testing.T) {
				g := effectstest.NewCatalogGame(t)
				me, opp := g.Seats[0], g.Seats[1]
				effectstest.AdvanceToMain(t, g)
				owner := opp
				if tc.mine {
					owner = me
				}
				// The chosen type matters to Metallic Mimic alone.
				effectstest.PushNamedTribePermanent(t, g, owner.ID, tc.name, "Creature — Angel", entryFilterOracle(t, tc.name), "Angel")
				top := effectstest.MlTop(me, hidden.name, hidden.typeLine, hidden.cost)
				manifestTop(t, g, me, me)

				if tc.exiled {
					if _, ok := effectstest.BattlefieldCard(g, top); ok {
						t.Fatal("the manifested 2/2 wasn't cast, so it should have been exiled")
					}
					return
				}
				checkManifest(t, g, top, tc.tapped, tc.counters)
			})
		}
	}
}

// Whose creature it is counts too: a card manifested from an opponent's
// library enters under the manifesting player's control.
func TestStolenManifestIsJudgedByItsController(t *testing.T) {
	for _, theirs := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.AdvanceToMain(t, g)
		owner := me
		if theirs {
			owner = opp
		}
		effectstest.PushPermanentForTest(g, owner.ID, "Authority of the Consuls", effectstest.AuthorityOfTheConsulsOracle, "Enchantment")
		top := effectstest.MlTop(opp, "Their Instant", "Instant", "{U}")
		manifestTop(t, g, me, opp)
		checkManifest(t, g, top, theirs, 0)
	}
}

// A listed body is what the permanent would be instead: Yedora's Forest
// is a land and no creature.
func TestYedorasForestIsJudgedAsALand(t *testing.T) {
	for _, tc := range []struct {
		name   string
		tapped bool
	}{{"Containment Priest", false}, {"Authority of the Consuls", false}, {"Root Maze", true}} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			effectstest.B12Push(g, me.ID, "Yedora, Grave Gardener", "Legendary Creature — Treefolk Druid", entryFilterOracle(t, "Yedora, Grave Gardener"), 5, 5)
			effectstest.PushPermanentForTest(g, opp.ID, tc.name, entryFilterOracle(t, tc.name), "Enchantment")
			bear := effectstest.B16Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2, "G")
			effectstest.AdvanceToMain(t, g)
			g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(bear) })
			effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
			effectstest.PassPriorityAroundTable(t, g)
			c, ok := effectstest.BattlefieldCard(g, bear)
			if !ok {
				t.Fatal("the Forest did not enter")
			}
			if !c.FaceDown || c.Tapped != tc.tapped {
				t.Errorf("face down %v, tapped %v, want face down and tapped %v", c.FaceDown, c.Tapped, tc.tapped)
			}
		})
	}
}

func manifestTop(t *testing.T, g *game.Game, controller, library *game.Player) {
	t.Helper()
	g.WithWriteLock(func() {
		if _, err := g.ManifestTopOfLibraryForEffect(controller.ID, library.ID); err != nil {
			t.Fatal(err)
		}
	})
}

func checkManifest(t *testing.T, g *game.Game, id uuid.UUID, tapped bool, counters int) {
	t.Helper()
	c, ok := effectstest.BattlefieldCard(g, id)
	if !ok {
		t.Fatal("the manifested card is not on the battlefield")
	}
	if !c.FaceDown {
		t.Fatal("the manifested card is face up")
	}
	if c.Tapped != tapped || c.Counters[game.CounterPlusOne] != counters {
		t.Errorf("entered tapped %v with %d counters, want %v with %d",
			c.Tapped, c.Counters[game.CounterPlusOne], tapped, counters)
	}
}
