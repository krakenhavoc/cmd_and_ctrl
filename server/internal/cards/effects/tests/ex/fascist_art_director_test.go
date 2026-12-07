package testsex

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// fascist_art_director_test.go — S82 seam S8-35 (#6479): protection from
// the artist of your choice, through the engine: a spell whose printing
// credits the artist can't target the Director, one by another artist can.

const fascistArtDirectorOracle = "c82e07e9-8e91-4f4c-a749-ebe97d9acf73"

func TestFascistArtDirectorGainsProtectionFromTheChosenArtist(t *testing.T) {
	spec, ok := effects.Lookup(fascistArtDirectorOracle)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec: %+v", spec)
	}
	g, me, _ := s835FADTable(t)
	director := effectstest.PushCatalogPermanent(g, me.ID, "Fascist Art Director", "Creature — Human Horror", fascistArtDirectorOracle, false)
	effectstest.FillPoolColored(me, "W", 2)
	if err := g.ActivateCatalogAbility(me.ID, director, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerWord(t, g, me.ID, "rebecca guay")

	var quals []game.ProtectionQuality
	g.ReadSnapshot(func() {
		if c, ok := g.LookupCardForEffect(director); ok {
			quals = game.ProtectionQualities(&c)
		}
	})
	found := false
	for _, q := range quals {
		found = found || (q.Kind == game.ProtectionQualityArtist && q.Value == "Rebecca Guay")
	}
	if !found {
		t.Fatalf("protection = %+v, want from the artist Rebecca Guay", quals)
	}

	for _, tc := range []struct {
		artist string
		legal  bool
	}{{"Rebecca Guay", false}, {"Mark Tedin", true}} {
		id := effectstest.PushArtHandCard(g, me, "Lightning Bolt", "Instant", tc.artist)
		g.WithWriteLock(func() {
			for i := range me.Hand.Cards {
				if me.Hand.Cards[i].InstanceID == id {
					me.Hand.Cards[i].OracleID = "4457ed35-7c10-48c8-9776-456485fdf070"
				}
			}
		})
		err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: director}}})
		if (err == nil) != tc.legal {
			t.Errorf("a Bolt by %s targeting the Director: err = %v, want legal=%v", tc.artist, err, tc.legal)
		}
	}
}

func s835FADTable(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	effectstest.InstallArtists(t, "Rebecca Guay", "Mark Tedin")
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	return g, g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
}
