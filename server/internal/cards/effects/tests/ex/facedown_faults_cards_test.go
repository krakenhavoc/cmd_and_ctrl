package testsex

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// facedown_faults_cards_test.go — face-down permanents against cards that
// move them, take their abilities or end the game around them.

// fdFaultCast casts a real catalog card at one card and resolves it.
func fdFaultCast(t *testing.T, g *game.Game, name, typeLine string, target uuid.UUID) {
	t.Helper()
	effectstest.CastCatalogSpell(t, g, name, typeLine, entryFilterOracle(t, name),
		[]game.TargetRef{{Kind: game.TargetCard, ID: target}})
	effectstest.PassPriorityAroundTable(t, g)
}

// fdFaultZone is the zone holding the one card of that name.
func fdFaultZone(g *game.Game, name string) game.ZoneKind {
	zones := []*game.Zone{g.Battlefield, g.Exile, g.Stack}
	for _, p := range g.Seats {
		zones = append(zones, p.Graveyard, p.Hand, p.Library)
	}
	for _, z := range zones {
		for _, c := range z.Cards {
			if c.Name == name {
				return z.Kind
			}
		}
	}
	return ""
}

// CR 304.4, CR 307.4: a manifested instant or sorcery that would come back
// to the battlefield remains in the zone it was put into. A manifested
// permanent card comes back face up.
func TestAManifestedInstantOrSorceryDoesNotComeBack(t *testing.T) {
	for _, tc := range []struct {
		typeLine      string
		blink, revive game.ZoneKind
	}{
		{"Instant", game.ZoneExile, game.ZoneGraveyard},
		{"Sorcery", game.ZoneExile, game.ZoneGraveyard},
		{"Artifact", game.ZoneBattlefield, game.ZoneBattlefield},
	} {
		hidden := game.Card{Name: "Hidden Card", TypeLine: tc.typeLine, ManaCost: "{U}"}

		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		fdFaultCast(t, g, "Cloudshift", "Instant", effectstest.ManifestTop(t, g, me, hidden))
		if got := fdFaultZone(g, hidden.Name); got != tc.blink {
			t.Errorf("Cloudshift on a manifested %s left it in %q, want %q", tc.typeLine, got, tc.blink)
		}

		g = effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me = g.Seats[g.Turn.ActiveSeat]
		id := effectstest.ManifestTop(t, g, me, hidden)
		fdFaultCast(t, g, "Supernatural Stamina", "Instant", id)
		g.WithWriteLock(func() {
			if err := g.DestroyPermanentForEffect(id); err != nil {
				t.Fatal(err)
			}
		})
		effectstest.PassPriorityAroundTable(t, g)
		if got := fdFaultZone(g, hidden.Name); got != tc.revive {
			t.Errorf("Supernatural Stamina on a manifested %s left it in %q, want %q", tc.typeLine, got, tc.revive)
		}
	}
}
