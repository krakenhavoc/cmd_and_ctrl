package protocol

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// granted_graveyard_purpose_view_test.go — #7024's second half. A
// graveyard card that prints no cast from there (Night's Whisper) carries
// its declared purpose once a permission opens it, its owner's
// (Snapcaster Mage's flashback, Mission Briefing) or another seat's
// (Wrexial). Since #6699 it carries it with no grant too.
func TestGrantedGraveyardCastCarriesItsPurpose(t *testing.T) {
	const nightsWhisper = "7ffae8f8-3006-4969-a339-6d30678f87ea"
	seed := func(t *testing.T) (*game.Game, *game.Player, *game.Player, uuid.UUID) {
		g := buildActiveGame(t)
		me, them := g.Seats[0], g.Seats[1]
		c := game.NewCard("Night's Whisper", me.ID)
		c.TypeLine = "Sorcery"
		c.ManaCost = "{1}{B}"
		c.OracleID = nightsWhisper
		c.KnownBy = map[uuid.UUID]bool{me.ID: true, them.ID: true}
		g.WithWriteLock(func() { me.Graveyard.PushTop(c) })
		return g, me, them, c.InstanceID
	}
	purposeOf := func(t *testing.T, g *game.Game, viewer, owner uuid.UUID, id uuid.UUID) *PurposeView {
		t.Helper()
		v := ViewOfGameFor(g, viewer.String())
		for _, c := range seatViewOf(t, v, owner).Graveyard.Cards {
			if c.InstanceID == id.String() {
				return c.Purpose
			}
		}
		t.Fatalf("viewer %s: the graveyard card is missing", viewer)
		return nil
	}

	t.Run("no grant", func(t *testing.T) {
		g, me, them, id := seed(t)
		for _, viewer := range []uuid.UUID{me.ID, them.ID} {
			if p := purposeOf(t, g, viewer, me.ID, id); p == nil || p.Draws != 2 {
				t.Errorf("viewer %s: ungranted Night's Whisper purpose = %+v, want its two draws (#6699)", viewer, p)
			}
		}
	})
	for _, tc := range []struct {
		name    string
		foreign bool
	}{{"owner's grant", false}, {"another seat's grant", true}} {
		t.Run(tc.name, func(t *testing.T) {
			g, me, them, id := seed(t)
			holder := me.ID
			if tc.foreign {
				holder = them.ID
			}
			grantOverCard(t, g, holder, id, game.CastPermission{Zone: game.ZoneGraveyard, Scope: game.ScopeCards})
			for _, viewer := range []uuid.UUID{me.ID, them.ID} {
				p := purposeOf(t, g, viewer, me.ID, id)
				if p == nil || p.Draws != 2 {
					t.Errorf("viewer %s: granted Night's Whisper purpose = %+v, want its two draws", viewer, p)
				}
			}
		})
	}
}
